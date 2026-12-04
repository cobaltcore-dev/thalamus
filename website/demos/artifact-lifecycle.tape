Output ../public/artifact-lifecycle.gif

Set Width 2000
Set Height 700
Set FontSize 22
Set TypingSpeed 10ms
Set WaitTimeout 30m
Require kubectl

Type `kubectl apply -f ../../examples/model-smollm2-cpu-prefetch.yaml`
Enter
Wait

Sleep 1s

Type `kubectl get jobs -n thalamus | grep smollm2-135m-prefetch`
Enter
Wait

Sleep 3s

Type `kubectl get modelartifact smollm2-135m-prefetch -n thalamus -w`
Enter
Wait+Screen /True/
Ctrl+C
Wait

Sleep 1s

Type `kubectl get pods -n thalamus | grep smollm2-135m-prefetch`
Enter
Wait

Sleep 10s
