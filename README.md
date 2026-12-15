# RNDG Offline Chunk Generator

Jednoduchý offline program v Go, který ze zdrojového souboru `2G` vybere náhodný offset, načte blok dat (`chunkSize`, ve výchozím nastavení `10 MiB`), provede náhodný počet transformací a zapíše výsledek do samostatného souboru pojmenovaného podle offsetu a použitých operací.

## Jak to funguje

1. Otevře zdrojový soubor `2G` a ověří, že jeho velikost je alespoň `chunkSize` (`10 MiB`).
2. Vybere náhodný `offset` tak, aby se do konce souboru vešel celý blok dat, a načte ho do bufferu přes `f.ReadAt`.
3. Zahájí název výstupního souboru prefixem `chunk-s<offset>`.
4. V náhodném počtu cyklů (`1` až `maxCycles`, výchozí `25`) náhodně vybírá operace:
   - `nic` – přeskočí se a do názvu se nezapisuje.
   - `b` – obrátí pořadí bajtů v bufferu (`backwards`) a připíše `b`.
   - `r<1..7>` – provede kruhovou bitovou rotaci celého bufferu doleva o `1` až `7` bitů a připíše `r<shift>`.
   - `x<1..255>` – provede bitový `XOR` každého bajtu se zadanou hodnotou `1` až `255` a připíše `x<val>`.
5. Přeskakuje bezprostřední opakování stejného typu operace za sebou (`op == lastOp`), aby nevznikaly zbytečné kroky.
6. Zapíše upravený buffer do výstupního souboru (například `chunk-s1504269958bx145r5`).

## Požadavky a spuštění

- Go (doporučeno 1.22+)
- Zdrojový soubor `2G` v pracovním adresáři (velikost alespoň `10 MiB`)

Spuštění:

```bash
go run main.go
```

Nebo sestavení binárky:

```bash
go build -o rndg .
./rndg
```

## Ověření kvality výstupu

Vygenerované bloky lze zkontrolovat například nástrojem `ent`:

```bash
ent chunk-s*
```
