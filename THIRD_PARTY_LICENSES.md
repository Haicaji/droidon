# Third-Party Licenses

droidon itself is distributed under the license in [LICENSE](LICENSE). This file lists the third-party code it depends on or borrows from.

## Code derived from poseidon

Parts of the agent and the payload type are derived from [poseidon](https://github.com/MythicAgents/poseidon):

- `agent_code/pkg/{profiles,responses,tasks,utils}` — protocol handling, task registry, response aggregation, crypto, structure definitions
- the `agentfunctions/` command definitions and the `build()` flow
- command implementations: `pty` is rewritten on plain `syscall` calls (no upstream `creack/pty`),
  `rpfwd`, `socks`, `portscan` and `pty` are adapted from upstream (portscan's port-range scanner
  uses a channel instead of golang.org/x/sync/semaphore, pty uses plain syscalls) (pty rewritten on plain `syscall`); the
  socks5 protocol handling in `socks` is based on armon/go-socks5 (MIT) via poseidon. The rest are
  `shell`, `ls`, `cat`, `pwd`, `cd`, `upload`, `download`, `ps`, `ifconfig`, `getuser`, `sleep`,
  `print_c2`

BSD-3-Clause:

```
Copyright (c) 2022, its-a-feature
All rights reserved.

Redistribution and use in source and binary forms, with or without modification, are
permitted provided that the following conditions are met:

1. Redistributions of source code must retain the above copyright notice, this list of
   conditions and the following disclaimer.
2. Redistributions in binary form must reproduce the above copyright notice, this list of
   conditions and the following disclaimer in the documentation and/or other materials
   provided with the distribution.
3. Neither the name of the copyright holder nor the names of its contributors may be used to
   endorse or promote products derived from this software without specific prior written
   permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS "AS IS" AND ANY EXPRESS
OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE IMPLIED WARRANTIES OF
MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE
COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL,
EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE
GOODS OR SERVICES; LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND
ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT (INCLUDING
NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF
THE POSSIBILITY OF SUCH DAMAGE.
```

## Icon

Derived from the poseidon icon.
