# snapshot-tools Specification

## Purpose

The three functions through which a model reads a snapshot folder: a list of the files, a cut of one file, and a search for a text. They are a Dagger module of their own, so that every workflow that learns from feedback uses them.

## Requirements

### Requirement: The snapshot tools are three functions over one folder

The module `modules/snapshot` SHALL offer an object that holds one folder, with the functions `files`, `read` and `search`. Each function SHALL return a text of at most 48,000 bytes, so that Dagger cuts no tool result. No function SHALL depend on the name of a workflow, on the format of a journal record or on the layout of a snapshot.

#### Scenario: A folder that is no snapshot is read the same way
- **WHEN** the folder holds two text files with any names, one of them in a sub-folder
- **THEN** `files` lists both, `read` returns a cut of each, and `search` finds a text in each

#### Scenario: A result stays under the limit of a tool result
- **WHEN** a file holds 30,000 characters of three bytes each, and `read` is called on it
- **THEN** the result holds at most 48,000 bytes

### Requirement: The function files lists the files with their sizes

`files(start)` SHALL list every file of the folder and of its sub-folders, sorted by path. For each file it SHALL give the path from the top of the folder and the size in bytes. It SHALL say how many files the folder holds. One call SHALL list at most 300 files, from the file number `start` on, and SHALL say how to read on when more files follow.

#### Scenario: The files of a snapshot folder are listed
- **WHEN** the folder holds `snapshot.json`, two files under `journals` and three files under `artifacts`
- **THEN** the result says that the folder holds six files, and lists each with its path, such as `journals/<run>.jsonl`, and its size in bytes, sorted by path

#### Scenario: A long list is read in parts
- **WHEN** the folder holds 700 files, and `files` is called with no start
- **THEN** the result lists the first 300 files, says that the folder holds 700 files, and names the start of the next call

#### Scenario: A call with a start lists from that file on
- **WHEN** the folder holds 700 files, and `files` is called with the start 600
- **THEN** the result lists the last 100 files, and names no next call

### Requirement: The function read returns a cut of one file

`read(path, start)` SHALL return the text of one file from the character `start` on, and at most 20,000 characters of it. The result SHALL name the path, which characters it holds, and how many characters the file has. It SHALL say how to read on when the file goes on after the cut.

#### Scenario: A short file is returned whole
- **WHEN** a file holds 900 characters, and `read` is called with no start
- **THEN** the result holds the whole text, says that it holds the characters 0 to 900 of 900, and names no next call

#### Scenario: A long file is cut
- **WHEN** a file holds 50,000 characters, and `read` is called with no start
- **THEN** the result holds the first 20,000 characters, says that the file has 50,000 characters, and names the start 20000 for the next call

#### Scenario: A cut starts at the given position
- **WHEN** `read` is called on that file with the start 20000
- **THEN** the cut begins with the character at the position 20000

#### Scenario: A cut of wide characters names where to read on
- **WHEN** a file holds 30,000 characters of three bytes each, and `read` is called with no start
- **THEN** the result holds fewer than 20,000 characters, and the start that it names for the next call is the position after its last character

#### Scenario: A start after the end gives no text
- **WHEN** a file holds 900 characters, and `read` is called with the start 5000
- **THEN** the result holds no text of the file, and says that the file has 900 characters

### Requirement: The function read refuses a path that is no file of the folder

When the folder holds no file at the path, `read` SHALL return a text that names the path and says that the folder holds no such file. It SHALL NOT fail the call, so that the model reads the text and goes on. A path that leaves the folder SHALL be refused in the same way.

#### Scenario: An unknown path is named
- **WHEN** `read` is called with the path `journals/r-none.jsonl`, and the folder holds no such file
- **THEN** the result names that path and says that the folder holds no such file

#### Scenario: A path that leaves the folder is refused
- **WHEN** `read` is called with the path `../bundle.json`
- **THEN** the result names that path and says that the folder holds no such file

### Requirement: The function search says where a text stands in the files

`search(text, path, start)` SHALL find each place where the text stands in the files, with no regard to upper and lower case. For each place it SHALL give the path of the file, the position of the first character, and the text around the place on one line. The position SHALL be a start that `read` takes. With a `path`, it SHALL search only that file, or only the files under that folder.

#### Scenario: A text is found with its position
- **WHEN** the text `NEEDLE` stands once in `journals/r-1.jsonl`, and `search` is called with `NEEDLE`
- **THEN** the result names that file and one position, and `read` of that file from that position returns a cut that begins with `NEEDLE`

#### Scenario: Upper and lower case do not matter
- **WHEN** a file holds `Needle`, and `search` is called with `needle`
- **THEN** the result names that place

#### Scenario: A search in one folder leaves the other files out
- **WHEN** a text stands in `snapshot.json` and in a file under `journals`, and `search` is called with the path `journals`
- **THEN** the result names the place under `journals` and no place in `snapshot.json`

#### Scenario: A text that stands nowhere gives no place
- **WHEN** no file holds the text
- **THEN** the result names the text and says that no file holds it

#### Scenario: An empty text is refused
- **WHEN** `search` is called with an empty text
- **THEN** the result says that a search needs a text, and names no place

### Requirement: A search with many places is read in parts

One call of `search` SHALL give at most 50 places, in the order of the paths and then of the positions, from the place number `start` on. It SHALL say how many places there are in all, and how to read on when more places follow.

#### Scenario: The first call gives the first 50 places
- **WHEN** the text stands at 120 places, and `search` is called with no start
- **THEN** the result gives 50 places, says that there are 120 places, and names the start 50 for the next call

#### Scenario: A later call gives the rest
- **WHEN** `search` is called for that text with the start 100
- **THEN** the result gives the last 20 places, and names no next call
