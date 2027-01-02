# Go + Linux Systems Machine-Coding Practice

## Purpose

This is a learning-first systems engineering track using small Go
projects designed like one-to-two-hour machine-coding rounds.

The primary objective is **understanding**: learn how Go programs
interact with Linux, how processes and operating-system resources work,
and why systems such as container runtimes are built the way they are.

The secondary objective is **interview readiness**: practise clarifying
requirements, choosing interfaces, implementing a focused solution,
testing edge cases, explaining trade-offs, and responding to code-review
questions.

This is not a race to build a miniature Docker. Each project should
teach one or two mechanisms properly before the next mechanism is
introduced.

## How to use this document in ChatGPT

When ready, say:

> Let's start the interview. Project 1.

The assistant should then act as a professional machine-coding
interviewer.

-   Stay in interviewer mode until I explicitly say: **"Exit interview
    mode; let's discuss."**
-   Give the project prompt, constraints, and acceptance criteria.
-   Ask one question at a time. Do not dump the solution or lead me
    through every implementation detail.
-   Let me explain my design before coding when a design decision
    matters.
-   Review the actual code and tests I provide. Do not claim to have
    inspected a repository unless it was actually accessible and
    inspected.
-   Challenge incorrect assumptions and explain the underlying concept
    when I am stuck.
-   Prioritise correctness, clarity, error handling, tests, and
    understanding over feature count.
-   Keep the scope achievable in roughly one to two hours. If a concept
    needs more time, split it into another project rather than rushing.
-   Do not introduce unnecessary abstractions or external libraries
    unless the requirements justify them.
-   At the end, give a clear assessment: what works, what is missing,
    important design issues, and what I should learn next.

The assistant must not leave interviewer mode just because I ask a
conceptual question. It should answer within the interview where
possible. Only the explicit exit phrase above changes the mode.

## Standard machine-coding workflow

Each project follows this sequence:

1.  **Problem statement** --- user story, expected behaviour, inputs and
    outputs.
2.  **Clarification** --- identify ambiguities and define edge cases.
3.  **Design** --- explain the proposed flow, API boundaries, and error
    model.
4.  **Implementation** --- write the solution independently.
5.  **Tests and experiments** --- verify normal cases, failure cases,
    and relevant OS behaviour.
6.  **Code review** --- inspect correctness, resource cleanup,
    concurrency, and maintainability.
7.  **Concept check** --- explain the Linux and Go mechanisms used.
8.  **Verdict** --- pass, pass with changes, or continue; then identify
    the next learning step.

A project is not complete merely because the happy path works.

------------------------------------------------------------------------

# Project roadmap

The sequence is progressive. Projects can be adjusted after each review,
but do not skip the fundamentals just to reach containerization sooner.

## Project 1 --- Process Runner

**Timebox:** 1--2 hours\
**Primary learning:** process creation and lifecycle in Go and Linux.

Build a small Go command that launches another executable with
arguments, waits for it, and reports its result.

Concepts: - Program versus process. - Parent and child processes. -
`os/exec` and `exec.Command`. - Arguments, environment variables, and
working directory. - Standard input, output, and error. - Waiting for a
child process. - Exit status and the difference between success and
failure. - Basic signal handling and cleanup.

Possible acceptance criteria: - Run a command with arguments. - Forward
or capture its output. - Wait for completion. - Report the child's exit
status correctly. - Handle a command that does not exist. - Handle a
child process that exits unsuccessfully. - Avoid using `panic` for
expected operational failures.

**Do not implement namespaces or cgroups in this project.** The goal is
to understand an ordinary process first.

## Project 2 --- Process Supervisor with Timeout

**Timebox:** 1--2 hours\
**Primary learning:** process lifecycle management.

Extend the idea into a small supervisor that can start a process,
enforce a timeout, stop it, and report why it ended.

Concepts: - Context cancellation and deadlines. - Signals and graceful
termination. - Waiting and reaping child processes. - Timeout versus
normal exit. - Cleanup when the parent is cancelled. - Basic lifecycle
states.

## Project 3 --- Go Syscall Explorer (Learning / Toy Project)

**Format:** Non-interview learning and practice project; not a timed
machine-coding round.  
**Timebox:** Several small sessions, each focused on one concept.  
**Primary learning:** understand what system calls are, what individual
syscalls do, and how Go programs use operating-system services.

Build a small command-line Go toy project called **Go Syscall Explorer**.
It is a collection of small, runnable experiments that demonstrate how
Go interacts with the operating system. The objective is understanding,
not building a production syscall tracer or replacing `strace`.

### What is a syscall?

A system call is a controlled entry point through which a user-space
program requests a service from the operating-system kernel. The kernel
validates the request, performs or coordinates the operation, and
returns a result or an error.

Learn:

- User space versus kernel space.
- Why applications need the kernel for operations such as files,
  processes, memory, and networking.
- What happens during a system-call transition at a high level.
- How syscall arguments, return values, and errors work.
- The difference between a syscall, a C library function, a Go API,
  and a runtime operation.
- How C's `errno` relates to errors returned through library wrappers.
- Why syscall names and details can vary across operating systems and
  CPU architectures.

### Syscalls to learn

For every syscall listed below, learn **what its name means, what
problem it solves, what arguments it accepts, what it returns, common
errors, and when it is used**. Do not memorise names without
understanding their behaviour.

| Syscall / interface | What it does |
|---|---|
| `read` | Reads bytes from a file descriptor into a buffer. |
| `write` | Writes bytes from a buffer to a file descriptor. |
| `openat` | Opens a file relative to a directory file descriptor, or relative to the current working directory when given a special directory value. |
| `close` | Closes a file descriptor. |
| `fork` | Creates a child process by duplicating the calling process. |
| `execve` | Replaces the current process image with a new program. |
| `wait4` | Waits for a child process state change and can collect its termination status and resource usage. |
| `getpid` | Returns the calling process's process ID. |
| `getppid` | Returns the parent process's process ID. |
| `kill` | Sends a signal to a process or process group. |
| `pipe` / `pipe2` | Creates a pipe represented by file descriptors for inter-process communication. |
| `dup` / `dup2` | Duplicates a file descriptor. |
| `fcntl` | Performs control operations on a file descriptor. |
| `socket` | Creates a communication endpoint. |
| `bind` | Assigns a local address to a socket. |
| `listen` | Marks a stream socket as ready to accept connections. |
| `accept` | Accepts an incoming socket connection. |
| `connect` | Connects a socket to a remote address. |
| `mmap` | Maps files or anonymous memory into a process's virtual address space. |
| `munmap` | Removes a memory mapping. |

Also learn `/proc` as a Linux process-information filesystem interface.
It is not itself a syscall.

### Toy project experiments

Implement these gradually as small Go subcommands or separate programs:

- `sysx info` --- print the current PID and parent PID.
- `sysx file` --- create a temporary file, write bytes, read them back,
  and close it.
- `sysx pipe` --- send a message through a pipe and read it at the other
  end.
- `sysx process` --- start a child command, wait for it, and report its
  exit status.
- `sysx signal` --- start a controlled child process and demonstrate
  sending a signal.
- `sysx socket` --- make a simple local client/server communication
  experiment.
- `sysx inspect <pid>` --- read selected process information from
  `/proc/<pid>` on Linux.

These are learning exercises, not a requirement to implement every
subcommand at once.

### How to learn each syscall

For each syscall or related group:

1. Explain in plain language what the syscall does and why it exists.
2. Identify its arguments, return value, and common failure cases.
3. Understand the kernel-level operation at a high level.
4. Write a tiny C example when it helps expose the low-level interface.
5. Implement the equivalent experiment in Go using the standard library
   or an appropriate syscall wrapper.
6. Predict which syscalls the program is likely to make.
7. Run it under `strace` on Linux and inspect the actual trace.
8. Explain why the observed trace may contain additional calls or differ
   from the prediction.
9. Record which details Go abstracts away.

### Tools and constraints

- Go is the primary language for the toy project.
- Use short C examples as supporting demonstrations; learning C
  programming broadly is not a prerequisite.
- Use `strace` to observe system calls on Linux. Do not build a
  replacement for it.
- Prefer Go's standard library. Use `golang.org/x/sys/unix` when a
  Linux-specific interface is needed and the standard library does not
  provide a suitable API.
- Do not assume one Go function maps to exactly one syscall. The Go
  runtime and standard library may perform additional operations.
- Keep Linux-specific experiments separate from code intended to run on
  macOS.
- Start with unprivileged experiments. This project must not require
  root, namespaces, cgroups, or privileged kernel changes.
- Keep each experiment small, safe, observable, and explainable.

### Expected outcome

By the end of this project, I should be able to:

- Explain what a syscall is and why programs use syscalls.
- Explain what each syscall covered in this project does, including its
  purpose, inputs, outputs, and common errors.
- Describe the user-space to kernel-space transition at a high level.
- Distinguish a syscall from a library function and a Go API.
- Write small Go experiments that use operating-system facilities.
- Relate Go APIs to the underlying Linux mechanisms without assuming a
  one-to-one mapping.
- Use `strace` to observe and explain system calls made by a Go program.

---

## Project 4 --- Pipes and Process Communication

**Timebox:** 1--2 hours\
**Primary learning:** how processes communicate through standard streams
and pipes.

Build a small command runner that connects one process's output to
another process's input, or captures output safely.

Concepts: - stdin, stdout, and stderr. - Pipes and buffering. -
`io.Reader` and `io.Writer`. - Backpressure at a basic level. - Closing
pipe ends and avoiding blocked processes. - Distinguishing process
errors from I/O errors.

## Project 5 --- Linux Process Inspection

**Timebox:** 1--2 hours\
**Primary learning:** observing processes through Linux interfaces.

Build a small process-inspection utility using available Linux process
information.

Concepts: - PIDs and parent PIDs. - `/proc`. - Process state and command
information. - The difference between a process ID and a process
handle. - Permissions and information that may not be readable.

Keep this project observational. Do not attempt to build a full `ps`
replacement.

## Project 6 --- Namespace Sandbox

**Timebox:** 1--2 hours for the first narrow exercise; expand only after
review.\
**Primary learning:** process isolation.

Create a controlled experiment that launches a child process in one
Linux namespace and demonstrates what changed compared with the host.

Concepts: - What a namespace isolates. - PID, UTS, mount, and network
namespaces. - `clone`/`unshare` concepts and Go's Linux-specific process
options. - Namespace membership and process visibility. - Required
privileges and capability constraints.

Start with one namespace, not all namespaces at once. Use a disposable
Linux environment such as a VM or a suitably configured container. Never
experiment with privileged isolation changes on a machine where failure
could disrupt important workloads.

## Project 7 --- Filesystem Isolation

**Timebox:** 1--2 hours per focused exercise.\
**Primary learning:** how a process sees its filesystem.

Build a small experiment that gives a child process a restricted
filesystem view.

Concepts: - Mount namespaces. - Mount points and propagation at a high
level. - `chroot` and its limitations. - `pivot_root` conceptually,
before attempting it. - Bind mounts and read-only mounts. - Root
filesystem layout and required runtime files.

Do not assume `chroot` alone is a secure container boundary.

## Project 8 --- cgroups v2 Resource Limits

**Timebox:** 1--2 hours for a single resource limit.\
**Primary learning:** resource accounting and control.

Build a small Go utility that places a process into a cgroup and applies
one resource limit, then observes the result.

Concepts: - What cgroups control, and what they do not isolate. -
cgroups v1 versus cgroups v2 at a high level. - CPU and memory
controls. - `cgroup.procs` and relevant control files. - Delegation,
permissions, and system configuration. - Measuring and verifying that a
limit actually took effect.

Start with one limit, such as memory. Add CPU only after the first
exercise is understood.

## Project 9 --- Minimal Container Lifecycle

**Timebox:** multiple one-to-two-hour stages, not one giant session.\
**Primary learning:** how the earlier mechanisms fit together.

Create a minimal experimental runner that combines: - Process
creation. - One or more namespaces. - A restricted filesystem view. - A
cgroup resource limit. - Signal forwarding and process cleanup.

This is a learning runtime, not a production container engine. Security
hardening, networking, image formats, capabilities, seccomp, and
production-grade lifecycle management are separate topics.

## Project 10 --- Connect the Concepts to Orbit

**Timebox:** design/review session, then small implementation tasks.

Map the mechanisms learned above to Orbit's workload execution needs.

Questions to investigate: - Which component should create and supervise
a workload process? - Where should resource configuration live? - How
should a worker report workload state? - How should cancellation and
worker shutdown affect child processes? - Which Linux operations require
elevated privileges? - What belongs in the daemon, and what belongs in a
separate execution component?

Do not redo Orbit's completed CLI, discovery, pairing, or daemon
features. Inspect the current Orbit repository before proposing changes,
and distinguish implemented functionality from planned work. Do not
start bug hunting unless I ask for it.

------------------------------------------------------------------------

# Technical ground rules

-   Use Go for the exercises.
-   Use Linux for Linux-specific behaviour. macOS is useful for ordinary
    Go process exercises, but it is not a substitute for testing Linux
    namespaces and cgroups.
-   Prefer a disposable Linux VM or a dedicated test environment for
    privileged experiments.
-   Explain the underlying syscall or kernel mechanism before relying on
    a high-level Go API.
-   Use standard-library APIs first. Add dependencies only when
    justified.
-   Return errors across component boundaries; let the application entry
    point decide how to present failures and choose the process exit
    code.
-   Do not use `panic` for expected user or operating-system errors.
-   Test failure paths: missing executable, permission denied, non-zero
    exit, cancellation, timeout, and cleanup.
-   Never claim a Linux isolation or resource limit works without
    verifying it from the operating system.

# What success looks like

By the end of this track, I should be able to:

1.  Explain what a syscall is and what the main syscalls studied in
    this track do.
2.  Explain how a Go program starts and manages another process.
3.  Understand the practical meaning of fork/exec-style process
    creation, waiting, signals, and exit status.
4.  Explain how pipes and file descriptors connect processes.
5.  Read basic Linux process information.
6.  Explain what namespaces isolate and what cgroups control.
7.  Understand the roles and limitations of `chroot`, mount namespaces,
    and cgroups.
8.  Build and explain a small experimental process-isolation runner.
9.  Make better architectural decisions when Orbit eventually executes
    workloads.

**Priority rule:** learning and correct mental models come first.
Interview speed comes second. A small, correct implementation that I can
explain is better than a large implementation I do not understand.
