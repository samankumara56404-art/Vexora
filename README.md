# VEXORA

A small, safe launcher for Minecraft Bedrock on 64-bit Windows.

**NOT AN OFFICIAL MINECRAFT PRODUCT. NOT APPROVED BY OR ASSOCIATED WITH MOJANG OR MICROSOFT.**

## Requirements
- Windows, 64-bit
- **An official, purchased copy of Minecraft: Bedrock Edition for Windows, or an Xbox Game Pass plan that includes it.** VEXORA does not include the game and does not support pirated copies. It cannot verify your purchase itself.
- Start Minecraft once before using VEXORA

## Game versions
VEXORA works with the Minecraft version you already have. It looks for settings in both the old (before 1.21.120) and new Windows folders. It never installs, removes or changes the game version.

## Features
VEXORA opens in its own window (using Microsoft Edge, which comes with Windows).

| Section | What it does |
|---|---|
| Performance | **Boost FPS** turns off VSync and costly graphics options and limits render distance. **Undo** restores them |
| Capes | Preview 12 capes or use your own 64x32 image, then make a cape pack with your skin |
| Account | Optional Microsoft sign-in on Microsoft's website, and sign out |
| Donate | Shows crypto addresses, if set. Donations unlock nothing |

## Capes
12 free original designs: Ember, Tide, Moss, Checker and Sunset (Common); Frost, Royal, Creeping Vine and Starfield (Rare); Lava Core, Aurora and Golden Diamond (Legendary).

## Security and privacy
- Does not inject into or modify the game
- The window talks only to a local address on your PC, protected by a random per-run key
- The login token is encrypted with Windows data protection. This does not protect against malware running as you
- Connects to GitHub for news, and to Microsoft only when you sign in
- No software can be promised bug-free. Report problems in Issues, without passwords or tokens

## Download
Get `Vexora.exe` from [Releases](../../releases) and compare it with `SHA256.txt`. It is unsigned, so Windows SmartScreen may warn you. Releases are early test builds.

## Limits
Capes come from a skin pack and may not be visible to other players. FPS gains depend on your PC.

## Build
    go test ./...
    go build -trimpath -ldflags "-H windowsgui" -o Vexora.exe .
