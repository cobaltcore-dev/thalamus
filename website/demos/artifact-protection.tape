Output ../public/artifact-protection.gif

Set Width 2000
Set Height 700
Set FontSize 22
Set TypingSpeed 10ms
Set WaitTimeout 30m
Require kubectl

Type `kubectl get model,modelartifact smollm2-135m-prefetch -n thalamus`
Enter
Wait

Sleep 3s

Type `kubectl delete modelartifact smollm2-135m-prefetch -n thalamus --wait=false`
Enter
Wait

Sleep 1s

Type `kubectl get modelartifact smollm2-135m-prefetch -n thalamus -o custom-columns=NAME:.metadata.name,FINALIZERS:.metadata.finalizers`
Enter
Wait

Sleep 1s

Type `kubectl delete model smollm2-135m-prefetch -n thalamus`
Enter
Wait

Sleep 3s

Type `kubectl get modelartifact smollm2-135m-prefetch -n thalamus`
Enter
Wait

Sleep 10s
