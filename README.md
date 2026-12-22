<h1 align="center"><img src="https://raw.githubusercontent.com/jouhariya/CPUeater/fb67f57cd9aec2be7e57328ea724905d66d7c7f2/assets/banner.svg" alt="CPUeater: finds out who ate your CPU" width="640"></h1>

[![ci](https://github.com/jouhariya/CPUeater/actions/workflows/ci.yml/badge.svg)](https://github.com/jouhariya/CPUeater/actions/workflows/ci.yml)

**Shows what is eating the CPU on a Linux machine, and explains why an app is being slowed down by its CPU limit.**

```
$ ./CPUeater
watching 95 groups on 12 CPUs for 10 seconds...

NAME   LIMIT  USED  THROTTLED  CAUSE             FIX
crowd  2.00   0.34  33%        too many threads  run at most 2 at the same time, or raise the limit
burst  0.50   0.09  33%        short bursts      raise the limit to 1 CPU, the most one thread can use
fixed  2.00   0.29  0%         not throttled     -
code   none   0.13  0%         not throttled     -
```

Look at `crowd`. It may use 2 CPUs and uses 0.34 on average, so a dashboard would call it healthy. In fact it is frozen in a third of its periods, and its users feel that as slow requests.

`fixed` does the same kind of work with the same limit, but with fewer threads. It is never frozen.

CPUeater finds apps like `crowd`, names the cause and suggests a fix. It can also keep watching in the background and send alerts to Slack, Microsoft Teams and other tools.

## Contents

- [The problem](#the-problem)
- [Results](#results)
- [Install](#install)
- [Use](#use)
- [How to read the table](#how-to-read-the-table)
- [How it works](#how-it-works)
- [How it decides](#how-it-decides)
- [How to apply the fix](#how-to-apply-the-fix)
- [Try it yourself](#try-it-yourself)
- [Design decisions](#design-decisions)
- [Code layout](#code-layout)
- [Tests](#tests)
- [Limits of this tool](#limits-of-this-tool)
- [Roadmap](#roadmap)
- [Questions](#questions)
- [Further reading](#further-reading)
- [License](#license)

## The problem

Docker, Kubernetes and systemd all let you limit how much CPU an app may use. It is easy to read a limit of 0.5 CPU as "the app runs at half speed". That is not what happens.

The Linux kernel turns the limit into an amount of CPU **time per period**. The period is normally 100 ms:

| Limit | CPU time allowed in every 100 ms |
|---|---|
| 0.2 | 20 ms |
| 0.5 | 50 ms |
| 1 | 100 ms |
| 2 | 200 ms, shared by all threads |

The app runs at full speed until that time is spent. Then the kernel freezes it until the next period starts, even if the rest of the machine is idle. This is called **throttling**.

### One thread, limit 0.5

A request needs 80 ms of CPU time:

```
time    0 ms            50 ms            100 ms      130 ms
        |   running     |     frozen     |  running  |
        |   50 ms       |     50 ms      |  30 ms    |
```

The user waits 130 ms for 80 ms of work.

### Eight threads, limit 2

The limit allows 200 ms of CPU time per period, and eight threads spend it together:

```
time    0 ms    25 ms                              100 ms
        | run   |             frozen               |
        8 x 25 ms = 200 ms, everything is spent
```

After 25 ms, all eight threads stop for the next 75 ms. A small request that arrives in that gap has to wait too.

### Why dashboards miss it

Most dashboards show average CPU use over many seconds. An app that works hard for a moment and then rests has a low average, so it looks healthy. Throttling happens inside single periods of 100 ms, where the average cannot show it.

## Results

`CPUeater bench` sends 100 requests that all need exactly the same work, and measures how long each one takes.

| CPU limit | p50 | p99 |
|---|---|---|
| 0.2 | 99 ms | 108 ms |
| 1, the suggested fix for short bursts | 33 ms | 36 ms |

**The fix made p99 three times faster.** p50 is the wait that half of the requests stay within. p99 is the wait that 99 of 100 stay within, so it shows what the slowest users feel.

The second result is about threads. Both apps work in bursts and have a limit of 2 CPUs:

| App | Threads | Average CPU used | Periods throttled |
|---|---|---|---|
| `crowd` | 8 | 0.34 | 33% |
| `fixed` | 2 | 0.29 | 0% |

Nearly the same CPU use, and no throttling at all.

All numbers were measured on a 12-CPU Ubuntu laptop. The benchmark ran in performance mode. That matters: with the laptop's normal power settings, the same 0.2 limit gave a p99 of 900 ms. A throttled app looks mostly idle, so the most likely reason is that the laptop lowers its clock speed to save power. Always compare numbers from the same power mode.

This is a benchmark with a made-up load. Your own app will give other numbers, so measure before and after any change.

## Install

To try it once without installing anything:

```bash
curl -fsSL https://raw.githubusercontent.com/jouhariya/CPUeater/main/run.sh | bash
```

[`run.sh`](run.sh) downloads the newest release for your machine, checks the file, runs it and cleans up. Add a command like this: `| bash -s -- bench`.

To install it, download the ready-made program for Intel and AMD machines:

```bash
curl -fLO https://github.com/jouhariya/CPUeater/releases/latest/download/CPUeater-linux-amd64
chmod +x CPUeater-linux-amd64
sudo mv CPUeater-linux-amd64 /usr/local/bin/CPUeater
```

For ARM machines, such as AWS Graviton or a Raspberry Pi with a 64-bit system, use `CPUeater-linux-arm64` instead. The [release page](https://github.com/jouhariya/CPUeater/releases) also has `checksums.txt`, so you can check your download.

With Go:

```bash
go install github.com/jouhariya/CPUeater@latest
```

From source:

```bash
git clone https://github.com/jouhariya/CPUeater
cd CPUeater
go build
```

With Docker:

```bash
docker build -t cpueater .
```

The result is one file of about 7 MB. It uses only the Go standard library and needs nothing else on the machine.

**You need** Linux with cgroup v2, such as Ubuntu 22.04 or newer. This command tells you which version you have:

```bash
stat -fc %T /sys/fs/cgroup    # cgroup2fs means version 2
```

## Use

### Scan the whole machine

```bash
CPUeater
```

It watches every service, container and desktop app for 10 seconds. Throttled apps come first, then the biggest CPU users. It works without root.

### Explain one app

```bash
CPUeater /sys/fs/cgroup/system.slice/crowd.service
```

```
watching for 10 seconds...
machine:   12 CPUs
limit:     2.00 CPUs
used:      0.36 CPUs
throttled: 34% of periods
cause:     too many threads
fix:       run at most 2 at the same time, or raise the limit
```

### Look from inside a container

A container can only see itself, so there is one row, called `this container`:

```
NAME            LIMIT  USED  THROTTLED  CAUSE         FIX
this container  0.50   0.09  33%        short bursts  raise the limit to 1 CPU, the most one thread can use
```

You do not have to go inside, though. A scan on the machine itself lists the same container with the short id that `docker ps` shows.

### Keep watching and get alerts

```bash
CPUeater watch    # in this terminal, until you press Ctrl+C
CPUeater start    # in the background
CPUeater stop     # stop the one in the background
```

It scans every 30 seconds and stays quiet until something changes:

```
18:33:50 burst on gtx is throttled in 33% of periods
Cause: short bursts
Fix: raise the limit to 1 CPU, the most one thread can use
```

When the app is fine again, it tells you that too: `burst on gtx is no longer throttled`. An alert needs two bad scans in a row with 25% or more of the periods throttled, so short peaks do not bother anyone.

`start` uses systemd, so CPUeater comes back after a crash:

| Command | Runs | Good for |
|---|---|---|
| `CPUeater start` | while you are logged in, without root | a laptop |
| `sudo CPUeater start` | from boot, even when nobody is logged in | a server |

**Send the alerts to Slack, Teams or another tool.** Create a webhook there. That is a private web address, and everything sent to it shows up as a message:

- **Slack:** create an app at [api.slack.com/apps](https://api.slack.com/apps) and turn on *Incoming Webhooks*.
- **Microsoft Teams:** open the menu of a channel, choose *Workflows*, then *Send webhook alerts to a channel*.
- **Discord, Mattermost and others:** look for *Webhooks* or *Integrations* in the settings.

Then give CPUeater the address. `read -s` keeps it off your screen and out of your terminal history:

```bash
read -rsp "Webhook address: " CPUEATER_WEBHOOK && export CPUEATER_WEBHOOK
CPUeater start
```

On a server, use `sudo --preserve-env=CPUEATER_WEBHOOK CPUeater start`. You only do this once, because `start` saves the address in a file that only its owner can read. Treat it like a password: anyone who has it can post in your channel.

### Use CPU on purpose

```bash
CPUeater eat 8
```

Eight threads work for 80 ms, then rest for 500 ms, until you stop it with Ctrl+C. Use this to create throttling and test the tool, or your alerts.

### Measure p50 and p99

```bash
CPUeater bench
```

## How to read the table

| Column | Meaning |
|---|---|
| `NAME` | The service, app, container or pod |
| `LIMIT` | The most CPU it may use, in CPUs. `none` means no limit |
| `USED` | CPUs used on average while watching. 0.50 is half of one CPU |
| `THROTTLED` | Share of periods in which it hit the limit and was frozen |
| `CAUSE` | Why it was throttled |
| `FIX` | What to change |

Apps that are not throttled and use less than 0.01 CPUs are left out.

## How it works

The kernel puts every service, container and pod into a **cgroup**, short for control group. Each cgroup is a folder under `/sys/fs/cgroup`, and the kernel publishes its limit and counters there as small text files.

**1. Find the groups.** Walk through `/sys/fs/cgroup` and keep every folder that has processes or a limit.

**2. Read the limit** from `cpu.max`:

```
50000 100000
```

This means 50,000 microseconds in every 100,000, so 0.5 CPUs. The word `max` in the first place means there is no limit.

**3. Read the counters** from `cpu.stat`, wait 10 seconds, and read them again:

| Counter | First | Second | Change |
|---|---|---|---|
| `usage_usec`, CPU time used in microseconds | 1,000,000 | 3,000,000 | 2,000,000 |
| `nr_periods`, periods so far | 50 | 150 | 100 |
| `nr_throttled`, periods in which it was frozen | 40 | 140 | 100 |

In this example the app used 2 seconds of CPU time in 10 seconds, so 0.2 CPUs. It was throttled in 100 of 100 periods.

**4. Explain it** with the rules in the next section.

**5. Find a readable name.** `app-gnome-firefox-4321.scope` becomes `firefox`. On a Kubernetes node, the names come from the log files in `/var/log/containers`, because each file name holds the pod, the namespace and the container.

## How it decides

Everything rests on one fact: **a single thread can never use more than 1 CPU.**

| What the tool sees | Cause |
|---|---|
| No limit, or throttled in less than 1% of periods | Not throttled |
| Uses 80% or more of its limit | Limit too low |
| Uses less than that, and the limit is below 1 CPU | Short bursts |
| Uses less than that, and the limit is 1 CPU or more | Too many threads |

**Limit too low.** The app uses nearly everything it may use, all the time. It simply has more work than the limit allows.

**Short bursts.** The average is low, yet the app hits its limit. So it works in bursts that spend the whole amount early in a period. With a limit below 1 CPU, one thread is enough to do that.

**Too many threads.** With a limit of 1 CPU, the app may use 100 ms in every 100 ms. One thread cannot use more than that, so it can never hit the limit alone. If the limit was hit anyway while the average is low, several threads must have run at the same time.

The 80% and 1% are rules of thumb. I chose 1% because p99 is about the slowest 1 in 100 requests, so throttling below that rarely shows up there.

## How to apply the fix

### Raise the limit

Kubernetes:

```yaml
resources:
  limits:
    cpu: "1"
```

Docker:

```bash
docker update --cpus 1 my-container
```

systemd:

```bash
sudo systemctl set-property my-app.service CPUQuota=100%
```

### Run fewer threads

Many programs start one thread per CPU. In a container they may count the CPUs of the whole machine and not the limit. On a server with 64 CPUs, that means 64 threads sharing a limit of 2.

| Program | Setting |
|---|---|
| Go 1.25 or newer | Follows the limit by itself, unless `GOMAXPROCS` is set |
| Go before 1.25 | `GOMAXPROCS=2` |
| Java | `-XX:ActiveProcessorCount=2` |
| nginx | `worker_processes 2;` |

### Which one to choose

Fewer threads stop the freezing, but they do not make the work smaller. Take one large job that needs 320 ms of CPU time, with a limit of 2:

| Choice | Time to finish | Frozen |
|---|---|---|
| 8 threads, limit 2 | about 115 ms | yes |
| 2 threads, limit 2 | about 160 ms | no |
| 8 threads, limit 8 | about 40 ms | no |

These times are calculated, not measured. The large job alone finishes sooner with 8 threads, even though it is frozen on the way. But while it is frozen, **every** other request in the same app is frozen too.

- If many small requests share the app, run fewer threads.
- If one large job has to finish quickly, raise the limit.
- In both cases, measure before and after.

## Try it yourself

Build the tool, then start three small services with known problems. This needs `sudo`, because it starts system services:

```bash
go build
sudo systemd-run --unit=burst -p CPUQuota=50%  "$PWD/CPUeater" eat 1
sudo systemd-run --unit=crowd -p CPUQuota=200% "$PWD/CPUeater" eat 8
sudo systemd-run --unit=fixed -p CPUQuota=200% "$PWD/CPUeater" eat 2
./CPUeater
sudo systemctl stop burst crowd fixed
```

You should see `short bursts` for `burst`, `too many threads` for `crowd`, and `not throttled` for `fixed`. On a machine with only a few CPUs, start them one at a time. Otherwise they compete with each other and may never reach their limits.

Measure the effect of a limit on p99:

```bash
sudo systemd-run -G -q --wait --pipe -p CPUQuota=20%  "$PWD/CPUeater" bench
sudo systemd-run -G -q --wait --pipe -p CPUQuota=100% "$PWD/CPUeater" bench
```

The same with Docker:

```bash
docker build -t cpueater .
docker run -d --name demo --cpus 0.5 cpueater eat 1
docker exec demo /CPUeater
docker rm -f demo
```

## Design decisions

**Read twice, not once.** The counters only go up, starting when the group is created. One reading cannot tell throttling that is happening now from throttling that happened last week.

**Use the time that really passed.** A sleep of 10 seconds can take slightly longer. Dividing by exactly 10 would make every result a little wrong.

**Notice restarts.** If an app restarts while the tool is watching, it gets a new group and its counters start again from zero. The difference would be negative, so the tool leaves out that app instead of printing nonsense.

**One goroutine per group.** All groups are watched at the same time, so 200 groups take 10 seconds, the same as one. A lock protects the shared list of results.

**Alert on changes, not on every scan.** Someone who gets the same message every 30 seconds soon stops reading them. The tool remembers what it has already said, and sends one message when a problem starts and one when it ends. If a message cannot be delivered, it tries again after the next scan.

**systemd runs the background part.** Nearly every Linux server already has it. It restarts the tool after a crash, starts it at boot and keeps the logs, so none of that has to be written again here.

**The webhook address stays secret.** It is read from the environment or a private file, not from the command line, where every user of the machine could see it. Go puts the full address into network errors, so the tool removes it before printing them.

**No Kubernetes login.** The pod names come from file names on the node. The tool needs no API access, no token and no extra permissions in the cluster.

**`eat` and `bench` are separate.** `eat` works for a fixed time, which makes steady bursts. `bench` does a fixed amount of work, which is the only fair way to compare waiting times.

**`eat` ignores the limit on purpose.** Since version 1.25, Go picks a thread count that fits the CPU limit. That is good for real apps, but it would hide the problem this tool has to show, so `eat` sets the number itself.

**An empty Docker image.** The final image holds only the program. There is no shell and no package manager in it, so there is less to update and less to attack.

## Code layout

| File | What it does |
|---|---|
| `main.go` | Reads the command and starts the right part |
| `limit.go` | Reads the CPU limit from `cpu.max` |
| `stat.go` | Reads `cpu.stat` twice and works out the averages |
| `explain.go` | Names the cause and the fix |
| `scan.go` | Finds all groups, watches them together and prints the table |
| `name.go` | Turns folder names into readable names |
| `watch.go` | Scans again and again, and decides when to send an alert |
| `alert.go` | Sends an alert to Slack, Teams and other tools |
| `background.go` | Starts and stops the background service |
| `eat.go` | Uses CPU on purpose |
| `bench.go` | Measures p50 and p99 |
| `explain_test.go`, `name_test.go`, `alert_test.go` | Tests |
| `run.sh` | Runs the newest release without installing it |
| `CHANGELOG.md` | What changed in each version |
| `Dockerfile` | Builds the small image |
| `.github/workflows/ci.yml` | Runs the tests on every push and builds the downloads |

## Tests

```bash
go vet ./...
go test ./...
```

- `explain_test.go` checks each cause with made-up numbers.
- `name_test.go` checks the name formats of systemd, Docker, Kubernetes, GNOME and snap.
- `alert_test.go` checks when an alert is sent, what each tool receives, and that the webhook address never shows up in an error.

The parts that decide something do not read files or wait, so the tests finish in milliseconds. The measuring is tested for real: on every push, GitHub Actions starts an app with a limit of 0.5 CPU, lets it work in bursts, and checks that the tool reports `short bursts`.

## Limits of this tool

- **cgroup v2 only.** Older systems such as Ubuntu 20.04 and Amazon Linux 2 use version 1. There the table stays empty.
- **It watches for 10 seconds.** Throttling that happens at another time is not seen. `watch` looks at 10 of every 30 seconds.
- **Alerts were tested against a small local web server.** The messages follow the documentation of each tool, but not every tool has been tried for real.
- **Below 1 CPU it cannot count threads.** It reports `short bursts` even if several threads caused it. Raising the limit to 1 is still a good first step. If the app is still throttled after that, the tool will name the threads.
- **Limits can be set higher up.** If a parent group is throttled, the apps below it are slowed down too. The tool shows this on the row of the parent, not on the rows of the apps.
- **Not tried on a real Kubernetes cluster yet.** The pod names have tests, but only with made-up data.
- **Only CPU limits.** An app can also be slow because of memory, disk, network or a busy machine. This tool does not look at those.

## Roadmap

- [x] Read limits and counters
- [x] Explain the three causes
- [x] Scan the whole machine
- [x] Readable names
- [x] Run in Docker
- [x] Measure p99 before and after a fix
- [x] Run the tests on every push, and offer ready-made downloads
- [x] Send alerts to Slack, Teams and other tools
- [x] Run in the background
- [ ] Test on a real Kubernetes cluster
- [ ] Support cgroup v1

## Questions

**Why is my app throttled when the machine is idle?**
A CPU limit is a hard limit. The kernel applies it even when nothing else wants the CPU.

**Should I remove CPU limits, then?**
It depends. Without a limit an app is never throttled, but one busy app can take CPU time from the others. In Kubernetes, some teams set only a CPU *request*, which gives each app a fair share when the machine is busy. Others keep limits, so that apps behave the same every day. This tool shows what your limits cost, so you can decide.

**How is this different from `top`?**
`top` shows how much CPU a process uses. It does not show its limit, how often it was frozen, or why.

**Does the tool slow down my machine?**
It reads a few small files for each group and sleeps for the rest of the 10 seconds. Run `time CPUeater` to see the cost on your machine.

**Does it change anything?**
It never changes your apps or their limits. You apply the fixes yourself, and a scan only reads files. Only `CPUeater start` writes something: a copy of itself, a systemd unit file, and the webhook address if you gave one. With `sudo` these are `/usr/local/bin/CPUeater`, `/etc/systemd/system/cpueater.service` and `/etc/cpueater.env`. Without, they are in `.local/bin`, `.config/systemd/user` and `.config` in your home folder. To remove it completely, run `CPUeater stop` and delete them.

**Does it run on Windows or macOS?**
No. CPU limits like these are part of the Linux kernel.

## Further reading

- [CFS Bandwidth Control](https://docs.kernel.org/scheduler/sched-bwc.html): how the kernel enforces CPU limits
- [Control Group v2](https://docs.kernel.org/admin-guide/cgroup-v2.html): what `cpu.max` and `cpu.stat` contain
- [Container-aware GOMAXPROCS](https://go.dev/blog/container-aware-gomaxprocs): how Go 1.25 avoids this problem

## License

[MIT](LICENSE). You may use, change and share it freely.
