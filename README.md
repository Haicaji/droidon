# droidon

<p align="center">
  <img alt="droidon Logo" src="documentation-payload/droidon/droidon.svg" height="30%" width="30%">
</p>

droidon is a Golang agent for Android: the payload is a plain executable that you push to the device and run from a shell.

This droidon instance supports Mythic 3.3.0+ and will be updated as necessary. It does not support Mythic 2.3 and lower.

## How to install an agent in this format within Mythic

Within Mythic you can run the `mythic-cli` binary to install this in one of three ways:

* `sudo ./mythic-cli install github https://github.com/user/repo` to install the main branch
* `sudo ./mythic-cli install github https://github.com/user/repo branchname` to install a specific branch of that repo
* `sudo ./mythic-cli install folder /path/to/local/folder/cloned/from/github` to install from an already cloned down version of this agent repo

Now, you might be wondering _when_ should you or a user do this to properly add your agent to their Mythic instance. There's no wrong answer here, just depends on your preference. The three options are:

* Mythic is already up and going, then you can run the install script and just direct that agent's containers to start (i.e. `sudo ./mythic-cli start droidon`).
* Mythic is already up and going, but you want to minimize your steps, you can just install the agent and run `sudo ./mythic-cli start`. That script will first _stop_ all of your containers, then start everything back up again. This will also bring in the new agent you just installed.
* Mythic isn't running, you can install the script and just run `sudo ./mythic-cli start`.

Once installed, the payload type shows up under **Android** on the *Create Payload* page.

**Note**: `install folder -f` only recreates the container, it does **not** rebuild the image. If you changed container-side code (`Makefile`, `Dockerfile`, `agentfunctions/`), also run:

```bash
docker compose build droidon && docker compose up -d droidon
```

Changes in `agent_code/` alone do not need an image rebuild: that directory is bind-mounted into the container, so building a new payload picks the new code up.

## Documentation

The droidon documentation source code can be found in the `documentation-payload/droidon` directory. View the rendered documentation by clicking on **Docs -> Agent Documentation** in the upper right-hand corner of the Mythic interface.

## Building Outside of Mythic

If you want to build outside of Mythic, you can use the `Makefile` included in the project's `agent_code` directory. You will need to modify the variables at the top of the Makefile to match the C2 profile information you want to build into your agent.

To get all the pieces you need (like UUID and AES key), you need to build the agent within Mythic (or at least kick off an unsuccessful build), then copy that information. To find the information you need, simply go to the Payloads page and click the blue info icon. You'll see the UUID, encryption key, and any other information you need for building to put into your Makefile.

```bash
cd Payload_Type/droidon/droidon/agent_code
make build_arm64      # -> droidon_arm64-v8a
make push_arm64       # build + adb push + chmod
```

Run it on the device:

```bash
adb shell /data/local/tmp/droidon
```

`/data/local/tmp` is the only convenient directory Android lets you `exec` from. Root is optional; the agent checks `os.Geteuid() == 0` at runtime.
