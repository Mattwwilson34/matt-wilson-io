# Matt Wilson - Portfolio Website

Static HTML/CSS portfolio built with modern deployment practices. Features my
professional experience, major projects, and technical background.

🌐 **Live Site**: [mattwilson.io](https://mattwilson.io)

## Repository Structure

```
matt-wilson-io/
├── .github/workflows/   # Automated deployment
├── terraform/           # Infrastructure (DigitalOcean)
├── scripts/             # Server setup automation
├── resume/              # Resume source; build.sh renders static/resume.pdf
├── main.go              # Local file server for development
├── site_test.go         # Checks on the built pages
└── static/              # Website content, deployed as-is
    ├── index.html
    ├── styles.css
    ├── main.js
    └── deep-dives/      # Long-form articles
```

## Technology Stack

- **Frontend**: plain HTML and CSS, one small script, no build step
- **Infrastructure**: Terraform + DigitalOcean
- **Deployment**: GitHub Actions with automated SSL
- **Web Server**: Nginx

## Local Development

```bash
git clone https://github.com/Mattwwilson34/matt-wilson-io.git
cd matt-wilson-io
go run .
# Visit http://localhost:8080
```

## Checks

```bash
go test ./...
```

The tests parse every page under `static/` and check that internal links and
anchors resolve, that nothing is inline (the production Content Security
Policy only allows scripts and styles from files), that each page has its
metadata, that images have alt text, and that new-tab links use
`rel="noopener"`.

## Deployment

The site automatically deploys when changes are pushed to the `static/` directory. Infrastructure is managed with Terraform for reproducible deployments.

