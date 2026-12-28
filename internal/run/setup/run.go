package main

import "github.com/carsonoid/talk-kubectl/internal/demo"

const basePath = `./internal/run/setup/`
const script = `
# START RUN OMIT
k3d cluster delete kubectl-demo-1 || true
k3d cluster create kubectl-demo-1 --wait \
  --k3s-arg '--disable=metrics-server@all' \
  --k3s-arg '--disable=traefik@all'

k3d cluster delete kubectl-demo-2 || true
k3d cluster create kubectl-demo-2 --wait \
  --k3s-arg '--disable=metrics-server@all' \
  --k3s-arg '--disable=traefik@all'
# END RUN OMIT
`

func main() {
	err := demo.RunShellScript(basePath, script)
	if err != nil {
		panic(err)
	}
}
