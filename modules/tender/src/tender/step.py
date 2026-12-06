"""The step sort: it reads the notice of the run and the lessons, and builds the prompt.

A question or a slot content that the step cannot read ends the step as
invalid, with no model call. The model call, the check of the answer and the
envelope with bin.json are not built yet: slice S3 of the change
recall-policy-test builds them. The step takes the bundle as a dict and a
function that makes the chat, as the step rate of modules/cve does, so its
tests run without Dagger.
"""

from __future__ import annotations

from loom_role import role

# The tests import this file on its own, with no package around it.
if __package__:
    from . import prompts
else:
    import prompts


async def sort(bundle: dict, new_chat, tools=None) -> str:
    """Return the envelope of the step sort as JSON.

    new_chat makes the chat with the model, as in the step rate of
    modules/cve, and tools is the object whose function answer the model may
    call. A question or a slot content that the step cannot read ends the
    step as invalid, with no model call. For a notice that it can read, the
    step fails with NotImplementedError until the model call is built.
    """
    try:
        prompts.sort(bundle)
    except ValueError as err:
        return role.envelope("invalid", error=str(err))
    raise NotImplementedError("the model call of the step sort is not built yet")
