# SSH Portfolio

My portfolio, served over SSH instead of the web.

![The portfolio open in a terminal](docs/tui-welcome-tab.png)

```bash
ssh portfolio.adamdeleeuw.ca
```

## Status

The SSH server and deploy setup are stable. The content and styling are still being worked on, so expect placeholder pages and changes.

If you can't connect, open an issue and let me know what happened.

## Run it locally

```bash
git clone https://github.com/adamdeleeuw/ssh-portfolio.git
cd ssh-portfolio
go run cmd/server/main.go
ssh -p 2222 localhost
```

## Built with

Go, [Bubble Tea](https://github.com/charmbracelet/bubbletea), [Lip Gloss](https://github.com/charmbracelet/lipgloss), [Glamour](https://github.com/charmbracelet/glamour) and [gliderlabs/ssh](https://github.com/gliderlabs/ssh). It runs in Docker on an Oracle Cloud VM and deploys from GitHub Actions.

## License

The code is MIT licensed. The writing in `content/` is mine and isn't covered by the license. See [LICENSE](LICENSE).
