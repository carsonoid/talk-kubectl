package main

import "github.com/carsonoid/talk-kubectl/internal/demo"

const basePath = `./internal/run/get-output-go-template/`
const script = `
# START RUN OMIT
# full control with go templates
TEMPLATE='{{range .items}}{{.metadata.name}}: {{.status.phase}}{{"\n"}}{{end}}'
kubectl get pods -o go-template="$TEMPLATE"
# END RUN OMIT
`

func main() {
	err := demo.RunShellScript(basePath, script)
	if err != nil {
		panic(err)
	}
}
