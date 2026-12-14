suppressPackageStartupMessages(library(dplyr))

words <- tibble(w = strsplit("the quick cat and the lazy dog and the bat", " ")[[1]])
words |>
  count(w) |>
  mutate(len = nchar(w)) |>
  arrange(len, w) |>
  print()
