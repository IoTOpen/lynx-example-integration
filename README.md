# lynx-example-integration
Read live temperature measurements from IoT Open Lynx using [go-lynx](https://github.com/IoTOpen/go-lynx). This example discovers the temperature function over REST, subscribes to its MQTT topic, and prints each incoming measurement with its UTC timestamp. It does not create resources or fetch historical data.

## Run locally

1. Install Go 1.25 or newer. From the repository root, run `go test ./...` to check your setup without an IoT Open account.
2. Start [lynx-example-manager](https://github.com/IoTOpen/lynx-example-manager) in a test installation. Leave it running in a separate terminal: it publishes once per minute.
3. Run `cp lynx-integration.example.yml lynx-integration.yml`. Set `lynx.installation_id` to the same installation ID as the manager. For a self-hosted installation, change both the HTTPS API address and the MQTT TLS broker address.
4. Set `LYNX_API_KEY` to a key allowed to read the installation, devices and functions and to subscribe to the measurement topic. In Bash, use `read -rs -p 'API key: ' LYNX_API_KEY; echo; export LYNX_API_KEY` to keep the key out of shell history.
5. Run `go run .`. Wait for `Listening on …`, then for the manager's next reading. Press Ctrl+C to disconnect.

If discovery reports zero matches, check the installation ID and confirm the manager has created both the device and its function. If you see `Listening on …` but no readings, compare the topic with the manager's publish topic. Its numeric prefix is the installation's **client ID**, obtained via REST; `mqtt.client_id` identifies this subscriber and must be unique among active broker connections.

See the [platform API guide](https://lynx.iotopen.se/tech/docs/platform/api) for the REST and MQTT references.