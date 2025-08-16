# ableton-rpc

A lightweight application written in Go that automatically updates your Discord Rich Presence when Ableton Live
12 is running. It detects whether `Ableton Live 12 Standard` or `Ableton Live 12 Suite` editions are active and sets a
custom presence using the Discord RPC API.

![my_img](./assets/example.png)

## Installation

### Custom

#### Prerequisites

1. Go 1.24

#### Steps

1. Pull the repository and navigate to it on your system

2. Run the command in the root of the project folder

   2a. For windows:

   ```
   go build -ldflags="-H windowsgui" -o AbletonPresence.exe
   ```

   2b. For Mac OS:

   ```
   go build -o AbletonPresence .
   ```

3. Run the executable or process. The app will now be running in the background

4. To stop the app:

   4a. Access task manager with `Ctrl + Alt + Del`. Search for AbletonPresence.exe and stop the process.

   4b. Close the terminal

### Download

#### Windows

1. Download the [latest release](https://github.com/josiahroa/ableton-rpc/releases) for Windows.

2. Run the .exe

3. To stop the app, access task manager with `Ctrl + Alt + Del`. Search for AbletonPresence.exe and stop the process.

#### MacOS

1. Download the [latest release](https://github.com/josiahroa/ableton-rpc/releases) for Mac.

2. Run the terminal process

3. To stop the process, close the terminal.
