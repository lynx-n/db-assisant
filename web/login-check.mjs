import { chromium } from 'playwright'

const browser = await chromium.launch()
const page = await browser.newPage({ viewport: { width: 1440, height: 900 } })
const logs = []
page.on('console', (m) => {
  if (m.type() === 'error' || m.type() === 'warning') logs.push(`[${m.type()}] ${m.text()}`)
})
page.on('pageerror', (e) => logs.push(`[pageerror] ${e.message}`))

await page.goto('http://localhost:5173/sign-in', { waitUntil: 'networkidle' })
await page.screenshot({ path: '/tmp/shot-login.png' })

await page.fill('input[autocomplete="username"]', 'admin')
await page.fill('input[autocomplete="current-password"]', '123456')
await page.click('button[type="submit"]')
await page.waitForTimeout(3500)

console.log('FINAL_URL:', page.url())
await page.screenshot({ path: '/tmp/shot-after.png' })
console.log('CONSOLE:', logs.length ? '\n' + logs.join('\n') : '(clean)')
await browser.close()
