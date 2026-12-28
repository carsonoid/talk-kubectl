package main

import "github.com/carsonoid/talk-kubectl/internal/demo"

const basePath = `./internal/run/delete/`
const script = `
# START RUN OMIT
kubectl delete pod test
# END RUN OMIT
`

func main() {
	err := demo.RunShellScript(basePath, script)
	if err != nil {
		panic(err)
	}
}
