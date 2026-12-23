# Decisions of milestone 10

Decided by the agent on 2026-12-23, in the Towpath thread `way-in`. These are no architectural decisions, so they are no ADRs.

1. **The key of a start decides alone.** A second start with it gives the first run, also when it asks for something else. The seam says that it "gives back the first run".
2. **A program says who it is, and Loom does not check it.** On one computer there is one person. Only the kernel names a launch of a step, so no program may call itself one.
3. **Feedback over the web API is always that of the person.** A workflow learns from it, and a program that corrects is not a person.
4. **The first revision sets the kind of an artifact.** No later one changes it, and `loom artifact edit` keeps it. An edited artifact would otherwise fall out of its list.
5. **A program writes project artifacts only.** A name such as `<run>/<name>` belongs to its run.
6. **A gate may say a title and a text.** Without them Loom makes them from the workflow, the step and the question.
7. **A rule goes by the value that a person sees,** which is the last correction. The value of the artifact stays beside it.
8. **One store has one loop.** With `loom up` it is easy to start a second one by mistake, and it would launch the running steps of the first again.
