## Sample functions with a delay to simulate readiness checks

Whether using OpenFaaS on Kubernetes or OpenFaaS Edge, functions may need a custom readiness check to prevent them appearing ready before they actually are.

Examples of processing may include:

* Downloading files / data
* Loading a dataset into memory
* Performing initial calculations, JIT warm-up, etc.
* Connecting to a database

When using OpenFaaS Edge, the default scale from zero gives up after 20 attempts, with a 100ms delay between each attempt. This can be adjusted in docker-compose.yaml.

The core change needed for each function is to:

* Update the handler of the function to handle a new, known path i.e. `/ready`
* Update the function annotations to include `com.openfaas.ready.http.path: "/ready"`

On Kubernetes, additional intervals and configuration can be set for fine-tuning.

See the [OpenFaaS docs on readiness checks](https://docs.openfaas.com/reference/workloads/#custom-http-health-checks) for more information.

