# igcli website

A static site for the IlyshaGram terminal client. It has no build step, no
JavaScript and no external fonts. Open `index.html` directly, or serve the
folder.

## Serve to the Radmin VPN network

Find this machine's Radmin address:

```powershell
Get-NetIPAddress -InterfaceAlias "Radmin VPN" -AddressFamily IPv4 |
  Select-Object InterfaceAlias, IPAddress
```

Add the firewall rule once, from an elevated PowerShell:

```powershell
.\scripts\open-site-firewall.ps1
```

Start the server. It binds to the Radmin address automatically:

```powershell
.\scripts\serve-site.ps1
```

Then open `http://<radmin-ip>:8124/` from another machine on the same Radmin
VPN network. On this machine the address was `26.40.159.83`, so the URL was
`http://26.40.159.83:8124/`.

To stop a detached server:

```powershell
.\scripts\stop-site.ps1
```

For local development without Radmin, use:

```powershell
python -m http.server 8124 --directory site
```

Then open `http://127.0.0.1:8124/`.

## Direction

Reading this as a product and documentation site for terminal users, in a field
manual / editorial style, with dial ENERGY 2 / RHYTHM 2 / MOTION 1.

- Paper, ink and one oxide accent. The palette is small on purpose.
- Serif headings for the manual voice, sans body for screen reading, monospace
  only for commands, keys and paths.
- The terminal screenshots are the product evidence. There is no fake terminal
  frame and no decorative illustration.
- The screenshots were captured from a real igcli session. The public support
  account is shown because its profile and gifts are public. Private profile
  screenshots were not published.
- The offset shadow under the hero screenshot is a print register mark, not a
  floating card.

## Files

- `index.html`: overview, feature ledger, profile and gift screenshots, keys,
  plugin example and install steps.
- `docs.html`: client guide.
- `plugins.html`: plugin guide.
- `assets/site.css`: the whole design.
- `assets/*.png`: terminal screenshots. Full captures are 1152x834; the hero is
  a tighter crop of the login screen.
- `examples/`: the two example plugins, copied here so the site works when the
  folder is served on its own.
- `LICENSE`: the GPL-3.0 text, copied from the repository root.
- `robots.txt`: allows crawlers on a static host.
- `DELIVERY.md`: the last full antislop gate report.

## What to check after a change

- Every page has one `h1`, `lang="en"`, landmarks and a unique title.
- All local links and anchors resolve.
- No horizontal scroll at 390px, 768px, 1024px and 1440px.
- Every image has `alt`, `width` and `height`.
- Keyboard focus is visible and every link has a real destination.
- No em dash in the copy.
- The captions and screenshots still describe what the client actually does.

The last full gate report is in `DELIVERY.md`.
