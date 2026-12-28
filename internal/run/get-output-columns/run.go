package main

import "github.com/carsonoid/talk-kubectl/internal/demo"

const basePath = `./internal/run/get-output-columns/`
const script = `
# START RUN OMIT
# build your own table
COLS='NAME:.metadata.name,NODE:.spec.nodeName,IP:.status.podIP'
kubectl get pods -o custom-columns="$COLS"
# END RUN OMIT
`

func main() {
	err := demo.RunShellScript(basePath, script)
	if err != nil {
		panic(err)
	}
}
