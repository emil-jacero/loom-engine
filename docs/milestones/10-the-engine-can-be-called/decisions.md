# Decisions of milestone 10

Decided by the agent on 2026-12-23, in the Towpath thread `way-in`. These are no architectural decisions, so they are no ADRs.

1. **The key of a start decides alone.** A second start with it gives the first run, also when it asks for something else. The seam says that it "gives back the first run".
2. **A program says who it is, and Loom does not check it.** On one computer there is one person. Only the kernel names a launch of a step, so no program may call itself one.
3. **Feedback over the web API is always that of the person.** A workflow learns from it, and a program that corrects is not a person.
4. **The first revision that names a kind sets that of the artifact.** No later write by a person or a program changes it, and `loom artifact add` and `loom artifact edit` keep it. An edited artifact would otherwise fall out of its list.
5. **A program writes project artifacts only.** A name such as `<run>/<name>` belongs to its run.
6. **A gate may say a title and a text.** Without them Loom makes them from the workflow, the step and the question.
7. **A rule goes by the value that a person sees,** which is the last correction. The value of the artifact stays beside it.
8. **One store has one loop.** With `loom up` it is easy to start a second one by mistake, and it would launch the running steps of the first again.
9. **Feedback over the web API is the method `viewer`** in the list of methods of an artifact (ADR 0009, point 6). An artifact of a run takes it only when its workflow lists it. With no list, the artifact takes the command line only, as before. Each workflow that declares feedback lists it now. A project artifact has no workflow, and takes it.
10. **An answer can name the gate that it is for,** by the time at which the gate opened. A program answers late when a person was faster, and a run in a loop may then wait at the same step again.
11. **A misspelled field of a start is refused.** With `keys` in place of `key`, each repeat would start one more run, and each run costs money.
