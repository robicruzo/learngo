suppressPackageStartupMessages(library(dplyr))

read.csv("coffee.csv", colClasses = "character") |>
  mutate(
    qty = suppressWarnings(as.integer(qty)),          # "two" quietly becomes NA
    unit_price = suppressWarnings(as.numeric(unit_price))
  ) |>
  filter(!is.na(qty), !is.na(unit_price), qty > 0) |>
  group_by(store) |>
  summarise(sales = n(), revenue = sum(qty * unit_price)) |>
  arrange(desc(revenue), store) |>
  mutate(revenue = sprintf("%.2f", revenue)) |>
  as.data.frame() |>
  print(row.names = FALSE)
