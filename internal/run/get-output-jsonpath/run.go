package main

import "github.com/carsonoid/talk-kubectl/internal/demo"

const basePath = `./internal/run/get-output-jsonpath/`
const script = `
# START RUN OMIT
# pick out fields with jsonpath
kubectl get pods -o jsonpath='{.items[*].metadata.name}'
# END RUN OMIT
`

func main() {
	err := demo.RunShellScript(basePath, script)
	if err != nil {
		panic(err)
	}
}
