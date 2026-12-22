// Reads the application and service information Cloud Foundry provides
// through environment variables.

function parseJson (value) {
  if (!value) return undefined
  try {
    return JSON.parse(value)
  } catch {
    return undefined
  }
}

function appInfo (env = process.env) {
  const app = parseJson(env.VCAP_APPLICATION) || {}
  return {
    name: app.application_name,
    uris: (app.application_uris || []).join(', ') || undefined,
    space: app.space_name,
    index: env.CF_INSTANCE_INDEX,
    memoryLimit: app.limits?.mem,
    diskLimit: app.limits?.disk
  }
}

function firstService (env = process.env) {
  const services = parseJson(env.VCAP_SERVICES) || {}
  for (const instances of Object.values(services)) {
    if (Array.isArray(instances) && instances.length > 0) {
      const { label, name, plan } = instances[0]
      return { label, name, plan }
    }
  }
  return undefined
}

module.exports = { appInfo, firstService }
