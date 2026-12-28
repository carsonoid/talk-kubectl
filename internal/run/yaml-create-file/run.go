package main

import "github.com/carsonoid/talk-kubectl/internal/demo"

const basePath = `./internal/run/yaml-create-file/`
const script = `
# START RUN OMIT
kubectl get configmap create-demo -o yaml
# END RUN OMIT
`

func main() {
	err := demo.RunShellScript(basePath, script, demo.RunWithBatRewrite())
	if err != nil {
		panic(err)
	}
}
