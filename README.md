# korn
*Korn* is a toolset of utility to create and manipulate multiple Neovim
configurations on one host and generating Neovim plugin projects.

## Why?
The reasons that led me to develop Korn are varied. I was missing some dedicated
tooling for working with Lua in Neovim. On top of that, I didn’t want to mix the
configuration I use for my day-to-day work with the one I use for personal
projects. These diverge too much, and while Lazy is an excellent tool to keep
the editor lightweight, I found that trying to maintain everything together only
made my setup confusing. I was also working on a presentation plugin to use
Neovim as a slideshow presenter, which implicitly meant having a completely
separate use case from all the others. As I started working on Korn, I realized
that many of my different needs actually overlapped. That’s when it became clear
to me that Neovim’s plugin system was offering an opportunity I hadn’t fully
grasped before: turning my configuration into a set of composable modules I
could mix and match as I wished. This struck me as a very good practice to
adopt, so Korn’s design shifted toward that direction: instead of having one
massive, hard-to-maintain configuration, the idea was to modularize it into
plugins and then assemble different setups tailored to each use case. In this
scenario, Lazy turned out to be the only truly essential base dependency, so I
bundled its installation into the default build code. Korn itself doesn’t
prevent you from building a monolithic configuration. However, its philosophy
actively encourages modularization, in the hope that other users will see it as
the best way to keep their setup sustainable in the long run. There are many
alternatives for managing Neovim configurations as dotfiles — Chezmoi, for
instance. But I didn’t want to include versioning (which is optional anyway) in
this project, leaving it up to users to version their own builds. In my view,
those builds are little more than a collection of personal plugins, so they’re
easy enough to reproduce. Korn adopts a system somewhat similar to the familiar
kubectl. In a configuration file, it maintains a YAML database of configurations
and their paths. You can set a current one, but also add aliases to your
environment to launch specific setups. Standard CRUD operations are likewise
supported.

## Kornvimgen
* clean - delete a build from disc and from the builds database
* new - creates and scaffold code of a new Neovim configuration. It adds the
build and the path to the build database into the korn configuration file

## Korn
* list - list the builds
* run - run Neovim loading a specific build. It is useful to test a build
* alias - add an alias in the system to quickly launch a specific Neovim build
* sanitize (fix the configuration file) TBD

## Kornvimlua TBD
* new --plugin
* new --module
* new --doc

TBD

## Installation
### Prerequisites
- [Go](https://go.dev/doc/install) (version 1.18 or later)
- [Neovim](https://neovim.io/doc/user/starting.html#nvim-install) (version 0.9 or later)

### From Source
1. Clone the repository:
   ```bash
   git clone [https://github.com/korsmakolnikov/kornvimgen.git](https://github.com/korsmakolnikov/kornvimgen.git)
2. Build the executable
   ```bash
   go build ./cmd/[utility]
   ```
## Debian/Ubuntu
TBD

## Arch Linux
TBD

## Contribution
TBD
