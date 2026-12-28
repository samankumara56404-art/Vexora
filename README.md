# Emberlite

A small, safe launcher for Minecraft Bedrock on 64-bit Windows.

**NOT AN OFFICIAL MINECRAFT PRODUCT. NOT APPROVED BY OR ASSOCIATED WITH MOJANG OR MICROSOFT.**

## Features
- FPS-friendly graphics settings, with undo
- 12 free original capes, or your own, packed as a skin pack
- Optional Microsoft sign-in (device code; login token encrypted by Windows)
- Does not inject into or modify the game

## Download
Get `Emberlite.exe` from [Releases](../../releases). It is unsigned, so Windows SmartScreen may warn you. Releases are early test builds.

## Limits
Capes come from a skin pack and may not be visible to other players. FPS gains depend on your PC.

## Admin
Open `admin.html` to edit the news message, render distance and donation wallets.
Donations are optional and unlock nothing.

## Build
    go test ./...
    go build -trimpath -o Emberlite.exe .
