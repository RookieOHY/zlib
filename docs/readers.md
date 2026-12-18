# Local-network e-readers

zlib can send a downloaded book or any local file to an e-reader on the same
Wi-Fi network. The device's own Wi-Fi transfer feature must be open while you
send; zlib talks to it directly and never uploads through a cloud service.

| Device | Device-side feature | Default port | Command |
| ------ | ------------------- | ------------ | ------- |
| Boox (文石) | BooxDrop | 8085 | `zlib boox send ./book.epub` |
| iReader (掌阅) | WiFi Import (WiFi 导入) | 10123 | `zlib ireader send ./book.epub` |
| Hanwang (汉王) | WiFi Transfer (WiFi 传书) | 9310 | `zlib hanwang send ./book.epub` |

Each device has the same three commands:

```sh
zlib <device> find              # scan the local network
zlib <device> config --ip <ip>  # save the default device
zlib <device> config            # show the saved device
zlib <device> send ./book.epub  # send a file (--ip overrides the saved device)
```

`send` uses the saved device; when none is saved it scans the local network and
remembers a single match. If several devices answer, pick one with `--ip`.

## In the terminal interface

The download completion page offers **Send to Boox**, **Send to iReader** and
**Send to Hanwang** when the file format suits the device. The shell also
accepts:

- `/boox`, `/ireader`, `/hanwang` — pick a file to send
- `/boox send <file>`, `/ireader send <file>`, `/hanwang send <file>` — send a file directly
- `/boox config`, `/ireader config`, `/hanwang config` — save the device IP

## Device notes

- **Boox:** open BooxDrop on the device. `zlib boox config --ip <ip> --library`
  imports uploads into the device library instead of only saving them to the
  Books folder.
- **iReader:** open WiFi Import on the device (My → Tools → File Import → WiFi
  Import). The page shows the address to use.
- **Hanwang:** open WiFi Transfer (WiFi 传书) on the device and start the
  service. The page shows the address to use.

These devices do not expose a stable device identifier, so DHCP may change
the IP after a reboot. Pin the reader's address in your router when possible,
or run `find` again and update the saved address.

Saved device settings live in `~/.config/zlib/`: `boox.json`, `ireader.json`
and `hanwang.json`.
