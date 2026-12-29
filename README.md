# VEXORA

A small, safe launcher for Minecraft Bedrock on 64-bit Windows.

**NOT AN OFFICIAL MINECRAFT PRODUCT. NOT APPROVED BY OR ASSOCIATED WITH MOJANG OR MICROSOFT.**

## Requirements
- Windows, 64-bit
- **An official, purchased copy of Minecraft: Bedrock Edition for Windows, or an Xbox Game Pass plan that includes it.** VEXORA does not include the game and does not support pirated copies. It cannot verify your purchase itself.
- Start Minecraft once before using VEXORA

## Game versions
VEXORA looks for settings in both the old (before 1.21.120) and new Windows folders, so it is designed to work with 1.16.0.1 and newer. It has not been tested with real game installs. It does not download or switch game versions.

## Features
| Menu | What it does |
|---|---|
| 1. Boost FPS | Turns off VSync and several costly graphics options, and limits render distance. A backup is kept |
| 2. Undo | Puts back the settings VEXORA changed, keeping your other changes |
| 3. Cape pack | Pairs your skin with a built-in or your own 64x32 cape |
| 4. Sign in | Optional. You sign in on Microsoft's website; VEXORA never sees your password |
| 5. Sign out | Deletes the saved login and client ID |
| 6. Donate | Shows crypto addresses, if set. Donations unlock nothing |

## Capes
12 free original designs: Ember, Tide, Moss, Checker and Sunset (Common); Frost, Royal, Creeping Vine and Starfield (Rare); Lava Core, Aurora and Golden Diamond (Legendary).

## Security and privacy
- Does not inject into or modify the game
- The login token is encrypted with Windows data protection. This does not protect against malware running as you
- Connects to GitHub for news, and to Microsoft and Xbox only when you sign in
- No software can be promised bug-free. Report problems in Issues, without passwords or tokens

## Download
Get `Vexora.exe` from [Releases](../../releases) and compare it with `SHA256.txt`. It is unsigned, so Windows SmartScreen may warn you. Releases are early test builds.

## Limits
Capes come from a skin pack and may not be visible to other players. FPS gains depend on your PC.

## Build
    go test ./...
    go build -trimpath -o Vexora.exe .
