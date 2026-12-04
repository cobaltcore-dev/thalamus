Output ../public/artifact-no-prefetch.gif

Set Width 2000
Set Height 700
Set FontSize 22
Set TypingSpeed 10ms
Set WaitTimeout 30m
Require kubectl

Type `kubectl apply -f ../../examples/model-qwen2.5-0.5b-modelpack.yaml`
Enter
Wait

Sleep 1s

Type `kubectl get modelartifact qwen25-0-5b-modelpack -n thalamus`
Enter
Wait

Sleep 1s

Type `kubectl get pod -n thalamus -l thalamus.cloud/engine=qwen25-0-5b-modelpack-engine`
Enter

Sleep 10s
