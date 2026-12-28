package main

import "github.com/carsonoid/talk-kubectl/internal/demo"

const basePath = `./internal/run/apply/`
const script = `
# START RUN OMIT
# write the manifest to a file
cat > configmap.yaml <<YAML
apiVersion: v1
kind: ConfigMap
metadata:
  name: demo
data:
  key: value
YAML

kubectl apply -f configmap.yaml
# END RUN OMIT
`

func main() {
	err := demo.RunShellScript(basePath, script)
	if err != nil {
		panic(err)
	}
}
