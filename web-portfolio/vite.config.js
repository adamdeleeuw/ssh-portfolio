import { defineConfig } from 'vite'

// Stamps the build month (e.g. "December 2026") into index.html wherever
// %BUILD_DATE% appears. Vercel rebuilds on every push, so this reads as the
// page's last-updated date, man-page style.
const buildDate = () => ({
    name: 'build-date',
    transformIndexHtml(html) {
        const date = new Date().toLocaleDateString('en-US', {
            month: 'long',
            year: 'numeric',
            timeZone: 'America/Vancouver',
        })
        return html.replaceAll('%BUILD_DATE%', date)
    },
})

// https://vite.dev/config/
export default defineConfig({
    plugins: [buildDate()],
})
