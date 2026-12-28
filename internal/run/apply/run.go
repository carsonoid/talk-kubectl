package main

import "github.com/carsonoid/talk-kubectl/internal/demo"

const basePath = `./internal/run/apply/`
const script = `
# START RUN OMIT
kubectl apply -f - <<YAML
apiVersion: v1
kind: ConfigMap
metadata:
  name: demo
data:
  key: value
YAML
# END RUN OMIT
`

func main() {
	err := demo.RunShellScript(basePath, script)
	if err != nil {
		panic(err)
	}
}
