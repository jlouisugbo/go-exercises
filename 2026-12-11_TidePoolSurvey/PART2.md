# Tide Pool Survey — Part 2

Don't read this until `TestInputPart1` passes.

The lead biologist has the typed-up survey now, and she wants a map, not a list. For each species, she wants to know which pool is the best place to find it — the pool with the highest combined count of that species (combining any duplicate sightings in that pool first, exactly as in Part 1). If two or more pools are tied for a species' highest count, she wants the lower-numbered pool used — tide pools near the shore (the low numbers) are easier to get survey equipment to, so when it doesn't matter biologically, it should default to the more convenient one.

She's indexing the shoreline by pool number, so for each species she multiplies that best pool's number by the species' count there. Her final figure is the sum of those products across every species that appears anywhere in the survey.

### Example

Using the same survey as Part 1:

```
pool-1: 3 anemones, 12 barnacles

pool-2: 5 anemones, 2 anemones, 7 barnacles, 1 crabs

pool-3: 0 crabs, 9 barnacles
```

- **anemones**: pool-1 has 3, pool-2 has 5 + 2 = 7 combined. Pool 2 is highest, so its contribution is 2 × 7 = 14.
- **barnacles**: pool-1 has 12, pool-2 has 7, pool-3 has 9. Pool 1 is highest, so its contribution is 1 × 12 = 12.
- **crabs**: pool-2 has 1, pool-3 has 0. Pool 2 is highest, so its contribution is 2 × 1 = 2.

Summing the contributions: 14 + 12 + 2 = **28**.

## Part 2

For every species in the survey, find the pool with its highest combined count (lower pool number wins a tie), multiply that pool's number by the count, and sum the results across every species. What's the total?
