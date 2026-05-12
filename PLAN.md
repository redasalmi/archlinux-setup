# Arch Linux Bubble Tea TUI Installer Plan

## Goal

Create a Go Bubble Tea TUI installer for Arch Linux, inspired by `archinstall`, that can guide a user from the live ISO to a bootable, ready-to-use system.

The installer should support multiple views, mandatory package selection, optional package groups, installation profiles, safety checks, and a complete end-to-end installation flow.

## 1. Define the project scope

Core responsibilities:

- Pre-install checks
- Disk selection and partitioning
- Filesystem setup
- Mounting
- Mirror/pacman setup
- Base system installation
- Bootloader installation
- User/account setup
- Network setup
- Locale/timezone/keyboard setup
- Mandatory package selection
- Optional package groups
- Desktop/window manager setup
- Service enablement
- Post-install scripts
- Final validation and reboot prompt

Initial non-goals:

- Advanced dual-boot support
- Complex storage layouts by default
- Fully unattended enterprise provisioning
- Remote installs
- Custom ISO creation

## 2. Reference material

Use these as behavioral and technical references:

- `archinstall`
- Arch Wiki installation guide
- Calamares installer
- Fedora Anaconda
- Debian installer

Important ideas to borrow from `archinstall`:

- Collect configuration first
- Separate configuration from execution
- Show a final summary before destructive actions
- Support reusable profiles
- Make dangerous operations explicit

## 3. Installation lifecycle

Split the app into two major phases.

### Phase A: Configuration

No destructive changes happen in this phase.

Views:

1. Welcome
2. Environment check
3. Disk layout
4. Filesystem selection
5. Encryption option
6. Swap option
7. Boot mode detection
8. Kernel selection
9. Base packages
10. Network setup
11. Locale/timezone/keyboard
12. Hostname
13. Users/passwords
14. Bootloader
15. Desktop/profile selection
16. Optional packages
17. Services
18. Summary
19. Confirm destructive actions

### Phase B: Execution

Commands run in this phase.

Steps:

1. Partition disks
2. Format filesystems
3. Mount filesystems
4. Configure mirrors
5. Install base system
6. Generate fstab
7. Chroot configuration
8. Install bootloader
9. Enable services
10. Create users
11. Install optional packages
12. Run post-install hooks
13. Validate bootability
14. Finish screen

## 4. Proposed architecture

Keep the Bubble Tea UI separate from installer logic.

```txt
cmd/
  arch-tui/
    main.go

internal/
  app/
    model.go
    update.go
    view.go
    navigation.go

  tui/
    components/
    screens/
    styles/

  installer/
    config.go
    plan.go
    runner.go
    steps.go
    commands.go

  system/
    disks.go
    boot.go
    network.go
    locale.go
    pacman.go

  profiles/
    desktop.go
    packages.go
    services.go

  validation/
    checks.go

  logging/
    logger.go
```

Main flow:

```txt
TUI -> InstallConfig -> InstallPlan -> Runner -> Logs/Result
```

## 5. Central configuration model

Use one canonical install config object.

Conceptual fields:

```txt
InstallConfig
  TargetDisk
  PartitionLayout
  Filesystem
  Encryption
  Swap
  BootMode
  Bootloader
  Kernel
  Microcode
  Locale
  Timezone
  Keymap
  Hostname
  Users
  Network
  BasePackages
  DesktopProfile
  OptionalPackages
  Services
```

Rules:

- UI modifies config
- validation checks config
- installer consumes config
- execution should not ask new questions unless required

## 6. Supported installation profiles

Start with a small useful set.

### Base profiles

- Minimal CLI
- Developer workstation
- Desktop workstation
- Laptop
- Gaming
- Server

### Desktop environments/window managers

- None
- GNOME
- KDE Plasma
- XFCE
- Cinnamon
- Hyprland
- Sway
- i3

### Kernels

- `linux`
- `linux-lts`
- `linux-zen`
- `linux-hardened`

### Filesystems

Initial support:

- ext4
- btrfs

Later:

- xfs
- f2fs
- zfs, if desired

### Bootloaders

Initial support:

- systemd-boot for UEFI
- GRUB for BIOS/UEFI

## 7. Package selection strategy

Split packages into layers.

### Mandatory base packages

Always install:

```txt
base
selected kernel
linux-firmware
networkmanager
sudo
vim or nano
```

### Hardware-aware packages

Auto-suggest:

- Intel microcode
- AMD microcode
- GPU drivers
- Laptop utilities
- Bluetooth tools
- Wi-Fi firmware/tools

### Profile packages

Developer workstation example:

```txt
git
base-devel
openssh
curl
wget
zsh
tmux
```

GNOME example:

```txt
gnome
gdm
```

KDE example:

```txt
plasma
sddm
konsole
dolphin
```

Hyprland example:

```txt
hyprland
waybar
kitty
wofi
xdg-desktop-portal-hyprland
```

### Optional package groups

- Browsers
- Editors
- Terminals
- Shells
- Fonts
- Audio
- Printing
- Bluetooth
- Virtualization
- Containers
- Gaming
- Media
- Security tools
- Development languages

Each group should be selectable independently.

## 8. First views to build

Start with a minimal vertical slice.

Milestone 1 should be config-only and should not install anything.

Screens:

1. Welcome
2. Disk selection
3. Filesystem selection
4. Kernel selection
5. User setup
6. Package profile selection
7. Summary
8. Export config

Output:

- JSON or YAML install config

This allows the UX and config model to be tested without risking a disk.

## 9. Installer execution design

Represent install operations as explicit steps.

Each step should contain:

```txt
Step
  ID
  Title
  Description
  RiskLevel
  RequiresChroot
  DryRunCommand
  Execute()
  RollbackHint
```

Execution screen should show:

- Current step
- Progress
- Running command
- Live logs
- Failed command
- Retry/abort options
- Saved log path

Do not hide command output entirely. Arch installs often fail because of mirrors, firmware, network, disks, or partitioning.

## 10. Safety requirements

Must-have safeguards:

- Detect whether running from an Arch ISO/live environment
- Require root
- Detect UEFI vs BIOS
- Detect internet connectivity
- Warn if target disk has existing partitions
- Show target disk model, size, and path clearly
- Require typing the target disk name before wiping
- Final confirmation before partitioning
- Support dry-run mode
- Save full install config
- Save full install log
- Stop after critical command failure unless explicitly overridden

## 11. Command execution strategy

Avoid scattering shell commands throughout the UI.

Use a command runner abstraction:

```txt
Runner
  Run(command, args)
  RunChroot(command, args)
  Stream(command, args)
  DryRun(command, args)
```

Benefits:

- Easier logging
- Easier dry-run
- Easier testing
- Easier mocking
- Safer quoting
- Consistent error handling

Prefer commands with argument arrays instead of shell strings. Use shell only when unavoidable.

## 12. Bubble Tea state management

Keep state explicit.

Suggested model:

```txt
AppModel
  CurrentScreen
  History
  Config
  ValidationErrors
  InstallPlan
  ExecutionState
  TerminalSize
```

Navigation actions:

- Next
- Back
- Jump to section
- Save config
- Load config
- Quit

Each screen should own only local UI state where needed, then commit changes to `InstallConfig`.

## 13. Validation model

Validate continuously and before execution.

Examples:

- selected disk exists
- filesystem is supported
- bootloader is compatible with boot mode
- username is valid
- passwords match
- hostname is valid
- at least one kernel is selected
- packages exist
- desktop profile dependencies are valid
- encryption has a passphrase
- swap size makes sense
- EFI partition exists for UEFI

Validation should be separate from Bubble Tea.

## 14. Config import/export

Support config export early.

Initial format:

- JSON

Optional later format:

- YAML

Future CLI examples:

```bash
arch-tui --config install.json --dry-run
arch-tui --config install.json --install
```

Use cases:

- repeat installations
- debugging
- sharing configs
- unattended mode later

## 15. Testing strategy

Actual installation is hard to test, so test layers separately.

### Unit tests

- config validation
- package profile resolution
- partition plan generation
- command generation
- bootloader selection logic

### Integration tests

- run commands in dry-run mode
- generate install plan from config
- compare expected command sequence

### Manual tests

Use disposable VMs first.

Test scenarios:

- UEFI VM
- BIOS VM
- ext4 install
- btrfs install
- GNOME install
- minimal no-desktop install
- encrypted install later

## 16. Milestones

### Milestone 1: Project foundation

- Basic Bubble Tea app
- Navigation system
- Shared config model
- Summary screen
- Config export

No installer commands yet.

### Milestone 2: Hardware detection

- Root check
- Boot mode detection
- Disk listing
- Network check
- CPU vendor detection
- GPU detection

### Milestone 3: Package/profile system

- Base package resolver
- Kernel selection
- Desktop profiles
- Optional package groups
- Service resolver

### Milestone 4: Dry-run installer

- Generate install plan
- Print commands
- Save logs
- No disk writes

### Milestone 5: Minimal real install

Support only:

- one full disk
- UEFI
- ext4
- no encryption
- systemd-boot
- one user
- NetworkManager
- minimal packages

### Milestone 6: Desktop profiles

Add:

- GNOME
- KDE
- XFCE
- Hyprland
- Sway

### Milestone 7: More storage options

Add:

- btrfs subvolumes
- swapfile/swap partition
- LUKS encryption
- separate home partition

### Milestone 8: Robustness

- Better error recovery
- Retry failed pacman operations
- Mirror ranking
- Log viewer
- Config import
- Unattended mode

## 17. Recommended first implementation target

The best first working version is:

> A TUI that collects installation choices, validates them, shows a summary, and exports an install config file.

Do not start by running `pacstrap`.

Start by making the configuration flow reliable. Once the config model is stable, build the installer runner around it.
