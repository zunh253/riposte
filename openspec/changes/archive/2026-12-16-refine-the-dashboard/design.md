# Design

How it looks is in [docs/design.md](../../../../docs/design.md). Only these decisions aren't obvious from there.

- **A background only where the terminal told us its own.** The selected row gets the terminal's background with a little of the text colour mixed in, so it fits every theme. Without an answer, the mark at the edge and bold letters have to do.
- **No icon of our own in Rex.** Rex draws the icon of a tab from a fixed list of programs, and nothing a program sends changes that. A sign in the title is what every terminal shows.
- **The chosen team is underlined by the line below it.** That works without colours, and it's calmer than a reversed block. With so many teams that they need several lines, it's reversed as before.
