# Records docs/images/demo.gif - run with `task docs:demo`.
# Runs in a container with no network, on the made-up repos demo.sh builds
# there; mrm itself is unmodified.

Output docs/images/demo.gif

Set Shell bash
Set FontSize 18
Set Width 1200
Set Height 530
Set Padding 20
Set TypingSpeed 60ms
Set Theme "Catppuccin Mocha"

Env MRM_DEMO "/tmp/mrm-demo"
Env GIT_CONFIG_NOSYSTEM "1"
Env GIT_SSH_COMMAND "/vhs/docs/images/src/demo-ssh.sh"
Env GIT_SSH_VARIANT "simple"
Env XDG_CONFIG_HOME "/tmp/mrm-demo/xdg/config"
Env XDG_CACHE_HOME "/tmp/mrm-demo/xdg/cache"
Env XDG_STATE_HOME "/tmp/mrm-demo/xdg/state"

Hide
Type "bash docs/images/src/demo.sh $MRM_DEMO github && export HOME=$MRM_DEMO/home PATH=/vhs/bin/demo:$PATH && cd && clear"
Enter
Sleep 1s
Wait@60s
Show

# every repo
Type "mrm"
Sleep 400ms
Enter
Sleep 3s

# only the work ones
Type "/"
Sleep 400ms
Type "ws:work"
Sleep 800ms
Enter
Sleep 1200ms

# mark the platform group, then services/api
Down@400ms 1
Sleep 300ms
Space
Sleep 800ms
Down@250ms 3
Sleep 300ms
Space
Sleep 1200ms

# sync them: two fast-forward, the diverged one is left alone
Type "s"
Sleep 4s

# that one, in the detail pane
Type "g"
Sleep 200ms
Down
Sleep 1s
Type "l"
Sleep 5s
