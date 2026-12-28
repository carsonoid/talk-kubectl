package main

import "github.com/carsonoid/talk-kubectl/internal/demo"

const basePath = `./internal/run/setup/`
const script = `
# START RUN OMIT
# The simplest way to create a cluster:
#   k3d cluster create my-cluster
#
# Here we create one cluster per k3s version to compare them:
for v in 1.36.8 1.37.4 1.38.0-rc3; do
  minor=${v%.*}
  name=kubectl-demo-${minor/./-}
  k3d cluster delete $name || true
  k3d cluster create $name --wait \
    --image rancher/k3s:v$v-k3s1 \
    --k3s-arg '--disable=metrics-server@all' \
    --k3s-arg '--disable=traefik@all'
done
# END RUN OMIT
`

func main() {
	err := demo.RunShellScript(basePath, script)
	if err != nil {
		panic(err)
	}
}
