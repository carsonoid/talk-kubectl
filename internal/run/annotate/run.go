package main

import "github.com/carsonoid/talk-kubectl/internal/demo"

const basePath = `./internal/run/annotate/`
const script = `
# START RUN OMIT
kubectl annotate deployment web owner=carson
kubectl get deployment web -o jsonpath='{.metadata.annotations}'
# END RUN OMIT
`

func main() {
	err := demo.RunShellScript(basePath, script)
	if err != nil {
		panic(err)
	}
}
