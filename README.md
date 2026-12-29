# VEXORA

A small, safe launcher for Minecraft Bedrock on 64-bit Windows.

**NOT AN OFFICIAL MINECRAFT PRODUCT. NOT APPROVED BY OR ASSOCIATED WITH MOJANG OR MICROSOFT.**

## Requirements
- Windows, 64-bit
- **An official, purchased copy of Minecraft: Bedrock Edition for Windows, or an Xbox Game Pass plan that includes it.** VEXORA does not include the game and does not support pirated copies. It cannot verify your purchase itself.
- Start Minecraft once before using VEXORA

## Game versions
VEXORA looks for settings in both the old (before 1.21.120) and new Windows folders, so it is designed to work with 1.16.0.1 and newer. It has not been tested with real game installs. 
### Install an older version (experimental)
Pick a release from 1.16 up to the last build before 1.21.120. VEXORA downloads it from Microsoft, checks Microsoft's signature, backs up your worlds to `Vexora Backups` in your user folder, installs it and opens the game.

> **Warning:** this removes your installed Minecraft. Keep your own world backup. You need an owned copy or Game Pass and Windows Developer Mode. Old versions may not open newer worlds or join current servers. To go back, reinstall from the Microsoft Store.

The version list comes from [mc-w10-versiondb-auto-update](https://github.com/ddf8196/mc-w10-versiondb-auto-update).

## Features
VEXORA opens in its own window (using Microsoft Edge, which comes with Windows).

| Section | What it does |
|---|---|
| Performance | **Boost FPS** turns off VSync and costly graphics options and limits render distance. **Undo** restores them |
| Capes | Preview 12 capes or use your own 64x32 image, then make a cape pack with your skin |
| Versions | Installs an older release after a warning, then opens it |
| Account | Optional Microsoft sign-in on Microsoft's website, and sign out |
| Donate | Shows crypto addresses, if set. Donations unlock nothing |

## Capes
12 free original designs: Ember, Tide, Moss, Checker and Sunset (Common); Frost, Royal, Creeping Vine and Starfield (Rare); Lava Core, Aurora and Golden Diamond (Legendary).

## Security and privacy
- Does not inject into or modify the game
- The window talks only to a local address on your PC, protected by a random per-run key
- The login token is encrypted with Windows data protection. This does not protect against malware running as you
- Connects to GitHub for news and the version list, and to Microsoft for sign-in and version downloads
- No software can be promised bug-free. Report problems in Issues, without passwords or tokens

## Download
Get `Vexora.exe` from [Releases](../../releases) and compare it with `SHA256.txt`. It is unsigned, so Windows SmartScreen may warn you. Releases are early test builds.

## Limits
Capes come from a skin pack and may not be visible to other players. FPS gains depend on your PC.

## Build
    go test ./...
    go build -trimpath -ldflags "-H windowsgui" -o Vexora.exe .
