import time

st = time.time()

def handle(event, context):

    if event.path == '/ready':
        if time.time() - st < 5:
            return {
                "statusCode": 500,
                "body": "Not Ready"
            }

        return {
            "statusCode": 200,
            "body": "Ready"
        }

    return {
        "statusCode": 200,
        "body": "Hello from OpenFaaS!"
    }
