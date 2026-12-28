package main

import "github.com/carsonoid/talk-kubectl/internal/demo"

const basePath = `./internal/run/get/`
const script = `
# START RUN OMIT
kubectl get deploy,svc,pods
# END RUN OMIT
`

func main() {
	err := demo.RunShellScript(basePath, script)
	if err != nil {
		panic(err)
	}
}
