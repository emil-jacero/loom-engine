# plannotator-page Specification

## Purpose

How the Plannotator module turns a review in Plannotator into the result of a page: one of three results, one text, and one feedback record for each comment.

## Requirements

### Requirement: The Plannotator module turns a review into the result of a page

The module SHALL turn Plannotator's result and the text of the reviewed file into the result of a page of the kind `annotate`. Plannotator's decision `approved` gives the result `approve`, `annotated` gives `feedback`, and `dismissed` gives `none`. A result that the module cannot read gives `none`, with the reason as its text. The text of the result is Plannotator's feedback text, unchanged. Every record has the kind `comment`, the file's name as its target and the author kind `person`.

#### Scenario: An approved review gives approve
- **WHEN** Plannotator's result has the decision `approved` and no feedback text
- **THEN** the result is `approve`, with an empty text and no record

#### Scenario: An approved review keeps its comments
- **WHEN** Plannotator's result has the decision `approved` and a feedback text with one comment on a selection
- **THEN** the result is `approve`, with one record

#### Scenario: A review with feedback gives feedback
- **WHEN** Plannotator's result has the decision `annotated` and a feedback text with three comments
- **THEN** the result is `feedback`, its text is that feedback text, and it has three records

#### Scenario: A dismissed review gives none
- **WHEN** Plannotator's result has the decision `dismissed`
- **THEN** the result is `none`, with no record

#### Scenario: The real result of the prototype gives three records
- **WHEN** the module reads the result that a person produced in the prototype, with a general comment, a comment on a selection and a deletion
- **THEN** the result is `feedback` with three records, and each record names the file

#### Scenario: A review with no comment gives no record
- **WHEN** Plannotator's result has the decision `annotated` and the sentence that says that the reviewer has no feedback
- **THEN** the result is `feedback`, with no record

#### Scenario: A review with no readable result gives none
- **WHEN** Plannotator exits and leaves no result file, or a result that the module cannot parse
- **THEN** the page hands in the result `none`, its text gives the reason, and it has no record

### Requirement: The module sends its result again when the listener is not reached

When the post of the result does not reach the kernel's listener, the module SHALL send it again, up to five tries in all, with a longer wait before each new try. A post that the listener answers, with any status, MUST NOT be sent again.

#### Scenario: A result that does not reach the listener at once is sent again
- **WHEN** the first post of the result does not reach the kernel's listener, and the second post does
- **THEN** the listener gets the result once, and the module ends with no error

#### Scenario: A result that the listener refuses is not sent again
- **WHEN** the kernel's listener answers the post of the result with the status 409
- **THEN** the module sends no second post, and it ends with an error

### Requirement: Each comment type becomes a comment record

The module SHALL turn each item of Plannotator's feedback text into one record of kind `comment`. A general comment targets the whole file. A comment on a selection targets its quote. A deletion targets its quote, and its text says that the passage is to be removed, followed by the person's note. A direct edit of the file becomes one comment on the whole file that holds the diff. Any other item keeps its text on the whole file.

#### Scenario: A general comment targets the whole file
- **WHEN** the feedback text holds a general comment with the text "Global comment"
- **THEN** its record has no selector, and its value is "Global comment"

#### Scenario: A comment on a selection targets its quote
- **WHEN** the feedback text holds a comment on the selection "How Anthropic prompt caching works" with the text "Comment 1"
- **THEN** its record has that selection as its quote, and its value is "Comment 1"

#### Scenario: A deletion becomes a comment on its quote
- **WHEN** the feedback text holds a deletion of a selection with the note "I don't want this in the file."
- **THEN** its record has that selection as its quote, and its value says that the passage is to be removed and holds the note

#### Scenario: A direct edit becomes one comment with the diff
- **WHEN** the feedback text holds a section of direct edits with a diff
- **THEN** one record targets the whole file, and its value holds the diff

#### Scenario: An item of an unknown type becomes a comment on the whole file
- **WHEN** the feedback text holds an item of a type that the module does not know, such as a comment on an image
- **THEN** one record targets the whole file, and its value holds the item's text

### Requirement: A quote is found in the file's source

The module SHALL send, as the quote of a record, a span of the file's source that the kernel finds exactly once. It adds the text before or after a selection that is in the source more than once. For a selection that is not in the source as it stands, it searches the paragraph that Plannotator names, with the Markdown syntax taken out and runs of spaces as one. A selection that no search finds SHALL be sent as Plannotator returned it.

#### Scenario: A plain selection is sent as it is
- **WHEN** a selection is in the file's source exactly once
- **THEN** the record's quote is that selection, with no text before or after it

#### Scenario: A selection that is in the file twice gets its context
- **WHEN** a selection is in the file's source twice, once in the paragraph that Plannotator names
- **THEN** the record's quote with its text before or after it is in the source exactly once, in that paragraph

#### Scenario: A selection across a link is sent with the link's syntax
- **WHEN** the source holds `see the [pricing page](https://example.com/p) for details`, and the selection is "see the pricing page for"
- **THEN** the record's quote is `see the [pricing page](https://example.com/p) for`

#### Scenario: A selection across bold text is sent with its syntax
- **WHEN** the source holds `costs **twice** as much`, and the selection is "costs twice as"
- **THEN** the record's quote is `costs **twice** as`

#### Scenario: A selection across a line break of one paragraph is found
- **WHEN** a paragraph of the source runs over two lines, and the selection holds one space where the source holds the line break
- **THEN** the record's quote is the span of the source with its line break

#### Scenario: A selection that no search finds is sent as it is
- **WHEN** a selection runs across two paragraphs, and no search finds it in the source
- **THEN** the record's quote is the selection as Plannotator returned it

### Requirement: A comment that is shown again names its first record

The module SHALL show each comment that it is handed as a general comment on the page. The comment's text starts with the id of its record in brackets, then its first quote and its first text. In the result, a comment on a selection whose text holds such an id SHALL become a record that names that id in `repeats`, and the id SHALL leave its text. A general comment that still holds such an id MUST be left out of the result.

#### Scenario: A handed comment is shown with its id
- **WHEN** the module is handed the record `f-12` with the quote "see the pricing page" and the text "this figure is old"
- **THEN** it posts one general comment to the page whose text starts with `[f-12]` and holds that quote and that text

#### Scenario: A comment that is attached again names the first record
- **WHEN** the feedback text holds a comment on a selection with the text "[f-12] this figure is old"
- **THEN** its record has `repeats` set to `f-12`, and its value is "this figure is old"

#### Scenario: A shown comment that is not attached is left out
- **WHEN** the feedback text holds a general comment whose text starts with `[f-12]`
- **THEN** the result has no record for it

#### Scenario: A comment that cannot be posted leaves the review open
- **WHEN** the module is handed the record `f-12`, and the page refuses the post of that comment
- **THEN** the module reports on its error output that the comment is not shown, and the review goes on

### Requirement: The module pins Plannotator

The module SHALL run Plannotator in one pinned version. It MUST refuse a binary whose SHA-256 is not the pinned one.

#### Scenario: A binary with another checksum is refused
- **WHEN** the SHA-256 of the fetched binary differs from the pinned value
- **THEN** the page does not start, and the error names both values
