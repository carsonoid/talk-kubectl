package main

import "github.com/carsonoid/talk-kubectl/internal/demo"

const basePath = `./internal/run/get-output-yaml/`
const script = `
# START RUN OMIT
# the full object
kubectl get deployment web -o yaml
# END RUN OMIT
`

func main() {
	err := demo.RunShellScript(basePath, script, demo.RunWithBatRewrite())
	if err != nil {
		panic(err)
	}
}
