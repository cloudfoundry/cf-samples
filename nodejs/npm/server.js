const express = require('express')
const { appInfo, firstService } = require('./lib/cf-env')

const app = express()

function escapeHtml (value) {
  return String(value ?? '-').replace(/[&<>"']/g, (c) => ({
    '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;'
  })[c])
}

function row (label, value) {
  return `<tr><th>${label}</th><td>${escapeHtml(value)}</td></tr>`
}

app.get('/', (req, res) => {
  const info = appInfo()
  const service = firstService()
  const services = service
    ? row('Service', service.label) + row('Service name', service.name) + row('Service plan', service.plan)
    : row('Services', 'No services are bound to this app.')

  res.send(`<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Node.js on Cloud Foundry</title>
  <style>
    body { font-family: sans-serif; max-width: 40rem; margin: 2rem auto; padding: 0 1rem; }
    th { text-align: left; padding-right: 1rem; }
  </style>
</head>
<body>
  <h1>Hello from Node.js on Cloud Foundry</h1>
  <p>Grüße · こんにちは · 👋</p>
  <table>
    ${row('Buildpack', 'Node.js')}
    ${row('App name', info.name)}
    ${row('App URIs', info.uris)}
    ${row('Space', info.space)}
    ${row('Instance index', info.index)}
    ${row('Memory limit', info.memoryLimit === undefined ? undefined : `${info.memoryLimit}M`)}
    ${row('Disk limit', info.diskLimit === undefined ? undefined : `${info.diskLimit}M`)}
    ${row('Node.js version', process.version)}
    ${services}
  </table>
</body>
</html>
`)
})

if (require.main === module) {
  const port = process.env.PORT || 8080
  app.listen(port, (error) => {
    if (error) throw error
    console.log(`Listening on port ${port}`)
  })
}

module.exports = app
