## MODIFIED Requirements

### Requirement: Output location
The project SHALL be generated into `--dir` when given, otherwise into `./<name>`.
gobento SHALL refuse a target that exists and is not empty, and SHALL fill a
target that exists and is empty, including the current directory. It SHALL
refuse a target that is not a directory or whose parent directory does not
exist. Each refusal SHALL name the path and say what to do.

#### Scenario: Target directory is not empty
- **WHEN** the target directory exists and contains files
- **THEN** gobento exits non-zero and leaves the directory unchanged

#### Scenario: Generate into the current empty directory
- **WHEN** the user runs `gobento new shop --dir .` inside an empty directory
- **THEN** the project files are created directly in that directory

#### Scenario: Target is a file
- **WHEN** the target exists and is a file
- **THEN** gobento exits non-zero, says to choose a new or empty directory with `--dir`, and leaves the file unchanged

#### Scenario: Parent directory is missing
- **WHEN** the parent directory of the target does not exist
- **THEN** gobento exits non-zero, says to create it or choose another directory with `--dir`, and creates nothing

## ADDED Requirements

### Requirement: Network failures name the cause
When the `go` command or npm fails during generation because of the network,
the report SHALL start with a line that says so and names the setting to
check, `GOPROXY` or npm's `registry`. The failed command and its full output
SHALL follow. Other failures SHALL NOT be reported as network failures.

#### Scenario: Module proxy unreachable
- **WHEN** `go get` fails because the module proxy's host cannot be resolved or refuses the connection
- **THEN** the first problem line says that go could not download over the network and to check the connection and `GOPROXY`, and the failed command and go's output follow

#### Scenario: npm registry unreachable
- **WHEN** the scaffolder fails because npm cannot reach its registry
- **THEN** the first problem line says that npm could not download over the network and to check the connection and npm's `registry` setting, and the failed command and npm's output follow

#### Scenario: Failure that is not the network
- **WHEN** npm reaches the registry and fails with `E404`
- **THEN** gobento reports the failed command and npm's output without naming the network as the cause
