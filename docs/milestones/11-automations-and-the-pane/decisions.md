# Decisions of milestone 11 in loom-engine

Decisions that are no ADRs. The agent made them on 2026-12-24, in the thread `advisories`.

## A gate takes its question from a step

The title and the text of a gate were fixed words of the workflow, so they could not name the package or the score. A gate may now name a thing that a step gives, with `asks`. The fixed words stay as what stands there without it. A text with holes in it was the other way, and needs a small language of its own.

## A score stands in the list while its question waits

The step writes the score and then asks. So the Pane can tie the question to its row, as the mock shows it, and an old question that is approved late overwrites nothing. A score that waits counts for no other run, because a revision counts only when its run is delivered. An abandoned run leaves its last score in the list, with nothing that marks it as not approved.

## The model asks only about what decides between critical and not

A doubt is a missing fact that decides whether the severity is `critical`, or a text that tries to steer its score. With every missing fact as a doubt, eight of nine real scores waited, also low ones. The narrow rule is not exact: of four runs of one advisory, one asked. The missing fact stands in the reason each time.

## A program finds the package and the version

The model never says what is affected. A version that cannot be compared counts as one that may be affected, because a plain no would hide the advisory. The versions are compared by code of our own, so the tests need no package from outside.
