# A thing that is no text travels as a file in a folder

Status: that such a thing travels as a file was decided by the owner, 2026-12-23, with the plan of the Towpath thread `step-files`. The form was decided by the agent, 2026-12-24, in that thread, which builds it.

**Context.** Everything that a step took in or gave went as text inside JSON. JSON cannot hold the bytes of a picture, a video, a sound or a PDF. The decision binds `workflow.json`, the bundle, the envelope and every step module that works with such a thing. The drivers, in order: the bytes stay the same, no content stands in the journal, and no step of today has to change.

## Decided

1. **The declared media type says whether a thing is a file.** Text, and types that are text in all but name such as JSON and SVG, travel as before. So does `*/*` in `gives`, because a workflow of today hands over texts under it.
2. **A step that gives a file returns a folder.** The folder holds `envelope.json` and each file under its name. The kernel knows from `gives` that a folder comes, and has Dagger export it.
3. **A step that takes a file gets a folder,** as the argument `files`. The bundle names the place of each file and its digest.
4. **A memory declares what it takes,** with `media_type`. One that declares nothing takes text only.
5. **The kernel follows no link in a folder that a step returned.** It would read a file of the person for the step.
6. **A file has at most 100 MB,** and `LOOM_MAX_FILE_MB` changes that. A file over the limit ends the step at once: a second launch would make the same file and cost the same again. The limit holds when a file comes in, and not again when a step takes it.

The limit rests on this measurement, on a busy computer with 16 processors, with the engine of Loom. The time is that of a whole step, in seconds:

| Size | The step that makes the file | The step that reads it |
|---|---|---|
| 169 bytes | 1.6, 1.2, 1.2 | 1.5, 1.0, 1.0 |
| 1 MB | 1.1, 1.1, 1.3 | 1.1, 1.2, 1.2 |
| 10 MB | 2.2, 2.7, 4.4 | 2.2, 2.1, 4.0 |
| 100 MB | 2.5, 2.8, 3.9 | 2.3, 2.5, 4.3 |
| 500 MB | 14.3 | 6.4 |

## Considered

- **The bytes as base64 inside the JSON.** Rejected: the content would stand in the journal, and a third is added to its size.
- **Look at the bytes and decide then.** Rejected: a module has to know before it runs how it gets a thing, and a function in Dagger has one type of result.
- **Every step returns a folder.** Rejected: each module of today would have to change.
- **No limit.** Rejected: a file lies in the store, in the cache of the engine and, during a launch, in the temporary folder, which is in memory on many computers.

## Consequences

- Good: a step module of today works as it is.
- Good: a tool such as ffmpeg gets a file and writes a file.
- Bad: one module cannot serve a step that gives a file and one that does not, because its function has one type of result.
- Bad: the kernel sees the size only when the file has left the engine.
- Confirmation: the scenarios of the spec `step-files` are tests in `internal/kernel/files_test.go` and `cmd/loom/stub_files_integration_test.go`.

## Review when

A set of files should be one artifact, or files of several hundred megabytes become common.
