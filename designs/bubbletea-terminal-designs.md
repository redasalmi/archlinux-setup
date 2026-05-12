# Bubble Tea-doable Arch Installer TUI Designs

These designs are intentionally terminal-native: they avoid browser-only effects and use layouts that can be built with Bubble Tea, Lip Gloss, and Bubbles.

Aesthetic direction: **modern cockpit utility** — dark, precise, practical, high-contrast, with Arch cyan accents and clear destructive-action warnings.

## Palette

Use 256-color or truecolor terminals when available.

```txt
Background:      #080c0f
Panel:           #101820
Panel subtle:    #0c1217
Border:          #253440
Text:            #e7f0f2
Muted:           #8a9aa3
Dim:             #52636d
Arch blue:       #1793d1
Cyan accent:     #38d6ff
Green success:   #7cf2a3
Amber warning:   #ffc857
Red danger:      #ff5f73
```

Recommended styles:

```txt
Normal border:   rounded border, #253440
Focused border:  rounded border, #38d6ff
Danger border:   heavy/rounded border, #ff5f73
Selected item:   cyan foreground + subtle dark cyan background
Success item:    green foreground
Warning item:    amber foreground
```

## Design 1: Main configuration cockpit

Best for most configuration screens.

```txt
╭─ arch install cockpit ───────────────────────────────────────── root@iso ─╮
│                                                                           │
│ ╭─ Flow ─────────────╮ ╭─ Filesystem ───────────────────────╮ ╭─ Plan ───╮ │
│ │ ✓ Environment     │ │ Choose how Arch will store data.    │ │ Boot UEFI│ │
│ │ ✓ Disk            │ │                                     │ │ Disk nvme│ │
│ │ → Filesystem      │ │ ╭─────────────────────────────────╮ │ │ FS   ext4│ │
│ │   Kernel          │ │ │ > ext4                          │ │ │ Swap file│ │
│ │   User            │ │ │   Stable, boring, reliable      │ │ │ Kern lts │ │
│ │   Profiles        │ │ ╰─────────────────────────────────╯ │ │ DE   none│ │
│ │   Packages        │ │ ╭─────────────────────────────────╮ │ │ User reda│ │
│ │   Review          │ │ │   btrfs                         │ │ ╰─────────╯ │
│ │   Install         │ │ │   Snapshots and subvolumes      │ │             │
│ ╰───────────────────╯ │ ╰─────────────────────────────────╯ │             │
│                       │                                     │             │
│                       │ ! No destructive action happens     │             │
│                       │   until the final review screen.    │             │
│                       ╰─────────────────────────────────────╯             │
│                                                                           │
│ esc back · ? help · q quit                         enter continue →       │
╰───────────────────────────────────────────────────────────────────────────╯
```

### Bubble Tea implementation notes

- Outer shell: `lipgloss.JoinHorizontal` with three columns.
- Left: static stepper component.
- Center: screen-specific content.
- Right: compact summary component.
- Footer: global key hints.
- Use focused border on the center panel only.

## Design 2: Disk selection with risk-first layout

This should make the target disk impossible to misunderstand.

```txt
╭─ arch install cockpit / disk selection ───────────────────────────────────╮
│                                                                           │
│ ╭─ Disks ──────────────────────────────╮ ╭─ Selected disk ───────────────╮ │
│ │ > /dev/nvme0n1                       │ │ /dev/nvme0n1                 │ │
│ │   Samsung SSD 980 · 1.0T · nvme      │ │ Samsung SSD 980              │ │
│ │                                      │ │ Size: 1.0T                   │ │
│ │   /dev/sda                           │ │ Type: NVMe                   │ │
│ │   SanDisk USB · 32G · removable      │ │ Existing partitions: 3       │ │
│ │                                      │ │                              │ │
│ │   /dev/loop0                         │ │ ╭─ WARNING ────────────────╮ │ │
│ │   Arch ISO image · read-only         │ │ │ This disk has data.       │ │ │
│ ╰──────────────────────────────────────╯ │ │ It will be erased later.  │ │ │
│                                          │ ╰────────────────────────────╯ │
│                                          │                              │ │
│                                          │ Confirmation required later: │ │
│                                          │ type `nvme0n1` before wipe. │ │
│                                          ╰──────────────────────────────╯ │
│                                                                           │
│ ↑/↓ select · i inspect partitions · r rescan · enter continue             │
╰───────────────────────────────────────────────────────────────────────────╯
```

### Bubble Tea implementation notes

- Use `bubbles/list` or a custom list for disks.
- Right panel updates live with selected disk metadata.
- Highlight removable devices differently.
- Never place the destructive confirmation on this screen; keep it informational.

## Design 3: Package group picker

Practical for optional packages. Groups are easier than a huge flat package list.

```txt
╭─ arch install cockpit / packages ─────────────────────────────────────────╮
│                                                                           │
│ ╭─ Groups ───────────────╮ ╭─ Packages in Developer base ───────────────╮ │
│ │ [x] Developer base     │ │ Selected group installs:                  │ │
│ │ [x] Audio              │ │                                           │ │
│ │ [x] Fonts              │ │  git              base-devel             │ │
│ │ [ ] Gaming             │ │  openssh          curl                   │ │
│ │ [ ] Virtualization     │ │  wget             tmux                   │ │
│ │ [ ] Printing           │ │  zsh              man-db                 │ │
│ │ [ ] Bluetooth          │ │                                           │ │
│ │ [ ] Media tools        │ │ Services suggested:                      │ │
│ ╰────────────────────────╯ │  sshd.service                            │ │
│                            ╰───────────────────────────────────────────╯ │
│                                                                           │
│ ╭─ Resolved install impact ─────────────────────────────────────────────╮ │
│ │ Groups: 3 selected · Packages: 31 · Services: 1 · Extra size: ~420M   │ │
│ ╰───────────────────────────────────────────────────────────────────────╯ │
│                                                                           │
│ space toggle · / search · tab switch panel · e edit raw list · enter next │
╰───────────────────────────────────────────────────────────────────────────╯
```

### Bubble Tea implementation notes

- Left panel: checkbox list.
- Right panel: viewport with resolved packages.
- Bottom impact bar recalculates after every toggle.
- Add `/` search later, not in the first milestone.

## Design 4: Final review screen

This is the most important safety screen.

```txt
╭─ arch install cockpit / final review ─────────────────────────────────────╮
│                                                                           │
│ ╭─ Install summary ─────────────────────╮ ╭─ Destructive actions ───────╮ │
│ │ Boot mode      UEFI                   │ │ 1. Wipe /dev/nvme0n1        │ │
│ │ Disk           /dev/nvme0n1 · 1.0T    │ │ 2. Create GPT layout        │ │
│ │ Layout         Full disk              │ │ 3. Format EFI as FAT32      │ │
│ │ Filesystem     ext4                   │ │ 4. Format root as ext4      │ │
│ │ Swap           8G swapfile            │ │ 5. Install bootloader       │ │
│ │ Kernel         linux-lts              │ ╰────────────────────────────╯ │
│ │ Bootloader     systemd-boot           │                                │
│ │ Hostname       archbox                │ ╭─ Required confirmation ─────╮ │
│ │ User           reda                   │ │ Type the target disk name:  │ │
│ │ Profile        Developer workstation  │ │                              │ │
│ │ Desktop        Hyprland               │ │   nvme0n1_                  │ │
│ ╰───────────────────────────────────────╯ ╰──────────────────────────────╯ │
│                                                                           │
│ ╭─ Config ───────────────────────────────────────────────────────────────╮ │
│ │ Saved to: /root/arch-tui/install-2026-05-12-1440.json                 │ │
│ ╰───────────────────────────────────────────────────────────────────────╯ │
│                                                                           │
│ esc back · ctrl+s save config · enter start install                       │
╰───────────────────────────────────────────────────────────────────────────╯
```

### Bubble Tea implementation notes

- Use `bubbles/textinput` for confirmation.
- Disable install action until exact disk basename matches.
- Make the destructive actions list explicit and plain.
- Save config before allowing install.

## Design 5: Installation progress screen

Built around logs, not decorative progress.

```txt
╭─ arch install cockpit ───────────────────────── installing · do not power off ─╮
│                                                                                │
│ ╭─ Progress ───────────────╮ ╭─ Current command ─────────────────────────────╮ │
│ │ 58%                      │ │ pacstrap -K /mnt base linux-lts linux-firmware│ │
│ │ ████████████░░░░░░░░     │ ╰──────────────────────────────────────────────╯ │
│ │                          │                                                  │
│ │ ✓ Partition disk   00:18 │ ╭─ Live log ───────────────────────────────────╮ │
│ │ ✓ Format disks     00:09 │ │ :: Synchronizing package databases...        │ │
│ │ ✓ Mount target     00:03 │ │ core.db downloaded                           │ │
│ │ → Install base     05:12 │ │ extra.db downloaded                          │ │
│ │   Generate fstab   queued│ │ resolving dependencies...                    │ │
│ │   Configure users  queued│ │ checking keyring...                          │ │
│ │   Bootloader       queued│ │ installing linux-lts...                      │ │
│ ╰──────────────────────────╯ │ █                                            │ │
│                              ╰──────────────────────────────────────────────╯ │
│                                                                                │
│ v verbose · p pause autoscroll · ctrl+c request abort · log /var/log/arch-tui  │
╰────────────────────────────────────────────────────────────────────────────────╯
```

### Bubble Tea implementation notes

- Left: progress and step list.
- Right: command panel + `viewport` for streaming logs.
- Use a spinner only for the active step, not everywhere.
- Keep abort as “request abort”, then show a confirmation modal.

## Design 6: Error recovery screen

Make failures useful instead of scary.

```txt
╭─ arch install cockpit / install paused ───────────────────────────────────╮
│                                                                           │
│ ╭─ Step failed ─────────────────────────────────────────────────────────╮ │
│ │ Install base system                                                   │ │
│ │ Command: pacstrap -K /mnt base linux-lts linux-firmware                │ │
│ │ Exit code: 1                                                           │ │
│ ╰───────────────────────────────────────────────────────────────────────╯ │
│                                                                           │
│ ╭─ Likely cause ────────────────────────────────────────────────────────╮ │
│ │ Mirror timeout or package database sync failure.                       │ │
│ ╰───────────────────────────────────────────────────────────────────────╯ │
│                                                                           │
│ ╭─ Actions ─────────────────────────────────────────────────────────────╮ │
│ │ > Retry command                                                       │ │
│ │   Open log viewer                                                     │ │
│ │   Change mirrors                                                      │ │
│ │   Drop to shell                                                       │ │
│ │   Abort installation                                                  │ │
│ ╰───────────────────────────────────────────────────────────────────────╯ │
│                                                                           │
│ ↑/↓ select · enter confirm · esc view log                                  │
╰───────────────────────────────────────────────────────────────────────────╯
```

### Bubble Tea implementation notes

- This can be a modal-like full screen.
- Error state should retain install plan and log buffer.
- “Drop to shell” should be explicit and documented later.

## Design 7: Compact small-terminal fallback

For smaller TTYs, collapse to one column.

```txt
arch install cockpit · filesystem
────────────────────────────────
Step 3/9 · Filesystem

Choose storage format:

> ext4    stable default
  btrfs   snapshots/subvolumes

Current plan
Boot: UEFI
Disk: /dev/nvme0n1
Layout: full disk
Kernel: linux-lts

! No destructive action until review.

esc back · enter continue · q quit
```

### Bubble Tea implementation notes

- If width is below ~100 columns, use this compact layout.
- Same screen models; only render changes.
- This is important because live ISO terminal sizes vary.

## Component inventory

Build these reusable components first:

```txt
Shell
  top title
  optional subtitle/status
  footer key hints

Stepper
  done/current/pending states

SummaryPanel
  label/value rows

ChoiceList
  title, description, selected state

CheckboxGroup
  selected/unselected rows

WarningBox
  amber or red severity

ConfirmInput
  exact-match destructive confirmation

ProgressSteps
  done/current/queued/failed states

LogViewport
  streaming log lines with autoscroll

ErrorActionMenu
  retry/log/mirrors/shell/abort actions
```

## Recommended first visual milestone

Build these three screens first:

1. Main configuration cockpit
2. Package group picker
3. Final review screen

They will prove the layout system, navigation, selection states, summary panel, warnings, and text input confirmation before any installer commands exist.
