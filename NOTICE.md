# Notice

`igcli` is a fork of the open-source terminal client **tele** by
Vladimir Sorokin and contributors:

- https://github.com/sorokin-vladimir/tele

`tele` is licensed under the GNU General Public License, version 3. The full
license text is in [LICENSE](LICENSE). This fork keeps the same license; if you
distribute an `igcli` binary, the corresponding source must remain available.

The MTProto implementation is [gotd/td](https://github.com/gotd/td), and the
terminal interface is built with
[Bubble Tea](https://github.com/charmbracelet/bubbletea) and
[Lip Gloss](https://github.com/charmbracelet/lipgloss).

IlyshaGram-specific changes: connection to the private gramsrv endpoint,
reading its RSA key and home DC from `/owpengram/server-info`, phone-first and
sign-up login for a private deployment, the `igcli` name, and the fragment
shortcut.
