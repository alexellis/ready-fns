'use strict'

var state = {"ready": false}

function getReady() {
  setTimeout(() => {
    console.log('Ready function initialized')
    state.ready = true
    console.log('State:', state)
  }, 5000)
}

getReady()

module.exports = async (event, context) => {

  if (state.ready === false) {
    return context
      .status(500)
      .succeed({"error": "function not ready"})
  }

  const result = {
    'body': JSON.stringify(event.body),
    'content-type': event.headers["content-type"]
  }

  return context
    .status(200)
    .succeed(result)
}
