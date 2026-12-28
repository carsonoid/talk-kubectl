package main

import "github.com/carsonoid/talk-kubectl/internal/demo"

const basePath = `./internal/run/k3s/`
const script = `
# START RUN OMIT
# Download the single k3s binary, no install step needed
curl -sfL -o k3s https://github.com/k3s-io/k3s/releases/latest/download/k3s
chmod +x k3s

# Run a rootless server in the background and stop it when the script exits
./k3s server --rootless --write-kubeconfig=kubeconfig.yaml &
trap 'kill %1' EXIT

export KUBECONFIG=$PWD/kubeconfig.yaml
until kubectl get nodes 2>/dev/null; do sleep 1; done
# END RUN OMIT
`

func main() {
	err := demo.RunShellScript(basePath, script)
	if err != nil {
		panic(err)
	}
}
