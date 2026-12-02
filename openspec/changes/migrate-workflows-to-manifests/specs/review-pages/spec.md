# review-pages Specification

## MODIFIED Requirements

### Requirement: The kernel starts a page through Dagger

The kernel SHALL start a page as the `annotate` function (or declared `function`) of the resolved module that the method names, hand it the artifact as a file, and take its result through a local listener. The standalone test module `test/modules/stub-page` SHALL implement this contract with no external page program.

#### Scenario: A page function of a module returns its result
- **WHEN** a manifest gate names `test/modules/stub-page` as its `annotate` method, a person runs `loom open <run>`, and the stand-in page sends its canned result
- **THEN** the run moves on, `loom feedback list <run>` shows the records of the canned result, and the page's address no longer answers
