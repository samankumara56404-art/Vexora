package main

import (
	"archive/zip"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	// Community list of Microsoft update IDs. It holds no download links.
	versionsURL = "https://raw.githubusercontent.com/ddf8196/mc-w10-versiondb-auto-update/master/versions.json.min"
	updateURL   = "https://fe3.delivery.mp.microsoft.com/ClientWebService/client.asmx/secured"
	cdnPrefix   = "http://tlu.dl.delivery.mp.microsoft.com/"
)

type version struct{ name, id string }

var (
	uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}(-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}$`)
	nameRe = regexp.MustCompile(`^\d{1,4}(\.\d{1,5}){3}$`)
)

func versionKey(s string) (k []int) {
	for _, p := range strings.Split(s, ".") {
		n, _ := strconv.Atoi(p)
		k = append(k, n)
	}
	return
}

// parseVersions keeps releases from 1.16.0 up to the last UWP build, oldest first.
func parseVersions(data []byte) ([]version, error) {
	var raw [][]any
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	var out []version
	for _, e := range raw {
		if len(e) != 3 {
			continue
		}
		name, _ := e[0].(string)
		id, _ := e[1].(string)
		kind, ok := e[2].(float64)
		if !ok || kind != 0 || !nameRe.MatchString(name) || !uuidRe.MatchString(id) {
			continue
		}
		k := versionKey(name)
		if slices.Compare(k, []int{1, 16}) < 0 || slices.Compare(k, []int{1, 21, 120}) >= 0 {
			continue
		}
		out = append(out, version{name, id})
	}
	slices.SortFunc(out, func(a, b version) int { return slices.Compare(versionKey(a.name), versionKey(b.name)) })
	if len(out) == 0 {
		return nil, errors.New("the version list is empty")
	}
	return out, nil
}

func soapRequest(id string, now time.Time) string {
	const stamp = "2006-01-02T15:04:05.000Z"
	const wss = "http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-"
	const service = "http://www.microsoft.com/SoftwareDistribution/Server/ClientWebService"
	return `<s:Envelope xmlns:a="http://www.w3.org/2005/08/addressing" xmlns:s="http://www.w3.org/2003/05/soap-envelope">` +
		`<s:Header><a:Action s:mustUnderstand="1">` + service + `/GetExtendedUpdateInfo2</a:Action>` +
		`<a:MessageID>urn:uuid:` + newUUID() + `</a:MessageID><a:To s:mustUnderstand="1">` + updateURL + `</a:To>` +
		`<o:Security s:mustUnderstand="1" xmlns:o="` + wss + `wssecurity-secext-1.0.xsd">` +
		`<Timestamp xmlns="` + wss + `wssecurity-utility-1.0.xsd"><Created>` + now.UTC().Format(stamp) +
		`</Created><Expires>` + now.UTC().Add(5*time.Minute).Format(stamp) + `</Expires></Timestamp>` +
		`<wuws:WindowsUpdateTicketsToken wsu:id="ClientMSA" xmlns:wsu="` + wss + `wssecurity-utility-1.0.xsd" xmlns:wuws="http://schemas.microsoft.com/msus/2014/10/WindowsUpdateAuthorization">` +
		`<TicketType Name="AAD" Version="1.0" Policy="MBI_SSL"></TicketType></wuws:WindowsUpdateTicketsToken></o:Security></s:Header>` +
		`<s:Body><GetExtendedUpdateInfo2 xmlns="` + service + `"><updateIDs><UpdateIdentity><UpdateID>` + id +
		`</UpdateID><RevisionNumber>1</RevisionNumber></UpdateIdentity></updateIDs>` +
		`<infoTypes><XmlUpdateFragmentType>FileUrl</XmlUpdateFragmentType></infoTypes>` +
		`<deviceAttributes>E:BranchReadinessLevel=CBB&amp;CurrentBranch=rs4_release&amp;FlightRing=Retail&amp;InstallLanguage=en-US&amp;OSUILocale=en-US&amp;InstallationType=Client&amp;OSSkuId=48&amp;App=WU&amp;AppVer=10.0.17134.471&amp;OSArchitecture=AMD64&amp;IsFlightingEnabled=0&amp;TelemetryLevel=1&amp;OSVersion=10.0.17134.472&amp;DeviceFamily=Windows.Desktop</deviceAttributes>` +
		`</GetExtendedUpdateInfo2></s:Body></s:Envelope>`
}

// downloadLink returns the first URL on Microsoft's download servers.
func downloadLink(body io.Reader) (string, error) {
	d := xml.NewDecoder(body)
	for {
		t, err := d.Token()
		if err != nil {
			return "", errors.New("Microsoft returned no download for this version")
		}
		if s, ok := t.(xml.StartElement); ok && s.Name.Local == "Url" {
			var u string
			if d.DecodeElement(&u, &s) == nil && strings.HasPrefix(u, cdnPrefix) {
				return u, nil
			}
		}
	}
}

func resolve(id string) (string, error) {
	res, err := client.Post(updateURL, "application/soap+xml; charset=utf-8", strings.NewReader(soapRequest(id, time.Now())))
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return "", fmt.Errorf("Microsoft update service: HTTP %d", res.StatusCode)
	}
	return downloadLink(io.LimitReader(res.Body, 4<<20))
}

func fetchVersions() ([]version, error) {
	res, err := client.Get(versionsURL)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("version list: HTTP %d", res.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	return parseVersions(data)
}

func download(url, path string) error {
	hc := http.Client{Timeout: time.Hour, CheckRedirect: client.CheckRedirect}
	res, err := hc.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return fmt.Errorf("download: HTTP %d", res.StatusCode)
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	_, err = io.Copy(f, io.LimitReader(res.Body, 2<<30))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

func writeFile(path string, r io.Reader) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	_, err = io.Copy(f, r)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

// extract unpacks a package, refusing paths that would leave dir.
func extract(pkg, dir string) error {
	z, err := zip.OpenReader(pkg)
	if err != nil {
		return err
	}
	defer z.Close()
	for _, f := range z.File {
		name := filepath.FromSlash(f.Name)
		if !filepath.IsLocal(name) {
			return errors.New("unsafe path in package: " + f.Name)
		}
		// Loose registration requires the signature file to be left out.
		if f.FileInfo().IsDir() || f.Name == "AppxSignature.p7x" {
			continue
		}
		r, err := f.Open()
		if err != nil {
			return err
		}
		err = writeFile(filepath.Join(dir, name), r)
		r.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		f, err := os.Open(p)
		if err != nil {
			return err
		}
		defer f.Close()
		return writeFile(filepath.Join(dst, rel), f)
	})
}

// backupData copies worlds and settings before the installed game is removed.
func backupData(dest string) error {
	sources := map[string]string{}
	if d := os.Getenv("LOCALAPPDATA"); d != "" {
		sources["uwp"] = filepath.Join(d, "Packages", "Microsoft.MinecraftUWP_8wekyb3d8bbwe", "LocalState", "games", "com.mojang")
	}
	if d := os.Getenv("APPDATA"); d != "" {
		sources["gdk"] = filepath.Join(d, "Minecraft Bedrock", "Users")
	}
	for name, src := range sources {
		if _, err := os.Stat(src); errors.Is(err, os.ErrNotExist) {
			continue
		} else if err != nil {
			return err
		}
		if err := copyTree(src, filepath.Join(dest, name)); err != nil {
			return fmt.Errorf("backup failed, nothing was changed: %w", err)
		}
	}
	return nil
}

// checkManifest stops any other signed package from replacing the game.
func checkManifest(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var m struct {
		Identity struct {
			Name string `xml:",attr"`
		}
	}
	if xml.Unmarshal(data, &m) != nil || m.Identity.Name != "Microsoft.MinecraftUWP" {
		return errors.New("the download is not Minecraft; not installed")
	}
	return nil
}

const warning = `
*** WARNING - READ BEFORE INSTALLING ***
- This REMOVES your installed Minecraft and installs the older version.
- Worlds are copied to a backup folder first. Keep your own copy too.
- Old versions may not open newer worlds or join current servers.
- You must own Minecraft (bought or through Xbox Game Pass).
- Windows Developer Mode must be ON (Settings > System > For developers).
- To go back, uninstall Minecraft and reinstall it from the Microsoft Store.
- This feature is new and experimental. Use it at your own risk.`

func installVersion(dir string) error {
	if !gameInstalled() {
		return errors.New("install Minecraft from your Microsoft Store account first")
	}
	list, err := fetchVersions()
	if err != nil {
		return err
	}
	for i, v := range list {
		fmt.Printf("%-16s", v.name)
		if i%5 == 4 {
			fmt.Println()
		}
	}
	want := ask("\nType a version (Enter to cancel): ")
	i := slices.IndexFunc(list, func(v version) bool { return v.name == want })
	if i < 0 {
		return errors.New("cancelled: that version is not in the list")
	}
	fmt.Println(warning)
	if ask("Close Minecraft. Type INSTALL to continue: ") != "INSTALL" {
		return errors.New("cancelled, nothing was changed")
	}
	target := filepath.Join(dir, "versions", list[i].name)
	pkg := filepath.Join(dir, "download.appx")
	defer os.Remove(pkg)
	// Everything is downloaded and checked before the current game is touched.
	link, err := resolve(list[i].id)
	if err != nil {
		return err
	}
	fmt.Println("Downloading (this can take a while)...")
	if err := download(link, pkg); err != nil {
		return err
	}
	if err := verifySignature(pkg); err != nil {
		return err
	}
	if err := os.RemoveAll(target); err != nil {
		return err
	}
	fmt.Println("Unpacking...")
	if err := extract(pkg, target); err != nil {
		return err
	}
	if err := checkManifest(filepath.Join(target, "AppxManifest.xml")); err != nil {
		return err
	}
	backup := filepath.Join(os.Getenv("USERPROFILE"), "Vexora Backups", time.Now().Format("2006-01-02_150405"))
	if err := backupData(backup); err != nil {
		return err
	}
	fmt.Println("Backup folder:", backup)
	if err := register(filepath.Join(target, "AppxManifest.xml")); err != nil {
		return fmt.Errorf("install failed. Reinstall Minecraft from the Microsoft Store if it is missing: %w", err)
	}
	fmt.Println("Installed. Opening Minecraft", list[i].name)
	return openFile("minecraft:")
}
