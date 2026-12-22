const { test, before, after } = require('node:test')
const assert = require('node:assert/strict')
const { appInfo, firstService } = require('../lib/cf-env')

const vcapApplication = JSON.stringify({
  application_name: 'nodejs-npm',
  application_uris: ['nodejs-npm.example.com'],
  space_name: 'dev',
  limits: { mem: 256, disk: 1024 }
})

const vcapServices = JSON.stringify({
  'p-mysql': [{ label: 'p-mysql', name: 'my-db', plan: 'small' }]
})

test('appInfo reads VCAP_APPLICATION and CF_INSTANCE_INDEX', () => {
  assert.deepEqual(appInfo({ VCAP_APPLICATION: vcapApplication, CF_INSTANCE_INDEX: '0' }), {
    name: 'nodejs-npm',
    uris: 'nodejs-npm.example.com',
    space: 'dev',
    index: '0',
    memoryLimit: 256,
    diskLimit: 1024
  })
})

test('appInfo tolerates missing or invalid VCAP_APPLICATION', () => {
  assert.equal(appInfo({}).name, undefined)
  assert.equal(appInfo({}).uris, undefined)
  assert.equal(appInfo({ VCAP_APPLICATION: JSON.stringify({ application_uris: [] }) }).uris, undefined)
  assert.equal(appInfo({ VCAP_APPLICATION: 'not json' }).name, undefined)
})

test('firstService returns the first bound service, if any', () => {
  assert.deepEqual(firstService({ VCAP_SERVICES: vcapServices }), { label: 'p-mysql', name: 'my-db', plan: 'small' })
  assert.equal(firstService({ VCAP_SERVICES: '{}' }), undefined)
  assert.equal(firstService({}), undefined)
})

let server
let baseUrl

before(async () => {
  process.env.VCAP_APPLICATION = vcapApplication
  delete process.env.VCAP_SERVICES
  const app = require('../server')
  server = app.listen(0)
  await new Promise((resolve) => server.once('listening', resolve))
  baseUrl = `http://127.0.0.1:${server.address().port}`
})

after(() => server.close())

test('GET / renders the app information as UTF-8 HTML', async () => {
  const res = await fetch(`${baseUrl}/`)
  assert.equal(res.status, 200)
  assert.match(res.headers.get('content-type'), /text\/html; charset=utf-8/)
  const body = await res.text()
  assert.match(body, /Hello from Node\.js on Cloud Foundry/)
  assert.match(body, /Grüße · こんにちは · 👋/)
  assert.match(body, /nodejs-npm\.example\.com/)
  assert.match(body, /No services are bound to this app\./)
})
