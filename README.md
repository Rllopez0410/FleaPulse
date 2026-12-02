# FleaPulse

**Current Version: v1.1.0**

FleaPulse is a command-line application written in Go for analyzing Escape from Tarkov flea market pricing data and identifying potentially profitable trader flips.

The program collects historical flea market prices, stores them in an embedded SQLite database, calculates average minimum prices, and compares them against trader sell prices to identify potential profit opportunities.

With persistent database storage, FleaPulse retains historical pricing data between sessions, allowing users to view potential profit opportunities without performing a full market scan every time the application starts.

> **Note:** FleaPulse uses historical pricing data. Results do not guarantee current flea market prices or profits. It is intended as a guide for identifying items that may be worth watching or searching for on the flea market.

---

## Download

Precompiled versions of FleaPulse are distributed through the Releases section of this repository.

You **do not need Go or SQLite installed** to use a precompiled version.

Download the appropriate executable for your operating system:

| Operating System | Download |
|---|---|
| Windows 64-bit | `FleaPulse-windows-amd64.exe` |
| Linux 64-bit | `FleaPulse-linux-amd64` |
| macOS Intel 64-bit | `FleaPulse-macos-amd64` |

> **macOS:** The existing macOS release targets Intel (`amd64`) Macs.

---

## Running FleaPulse

### Windows

Open a terminal in the directory containing the executable and run:

```
.\FleaPulse-windows-amd64.exe
```

### Linux

Make the file executable if necessary:

```
chmod +x FleaPulse-linux-amd64
```

Then run:

```
./FleaPulse-linux-amd64
```

### macOS — Intel

Make the file executable if necessary:

```
chmod +x FleaPulse-macos-amd64
```

Then run:

```
./FleaPulse-macos-amd64
```

> Your operating system may display a security warning because FleaPulse binaries are currently unsigned.

FleaPulse automatically initializes its local SQLite database when launched. No additional database configuration is required.

---

## Features

### Market Analysis

- Retrieve Escape from Tarkov item data.
- Retrieve recorded flea market pricing data.
- Calculate average minimum flea market prices.
- Compare flea prices against trader sell prices.
- Identify potentially profitable trader flips.
- Sort profitable items by profit.

### Database and Persistence

- Embedded SQLite database.
- Persistent historical pricing data across application sessions.
- Automatic database initialization.
- Duplicate historical price prevention.
- Automatic historical price retention policy.
- SQL-based average price calculations.
- Automatic profit calculation at startup when historical pricing data is available.

### Application

- Interactive command-line interface.
- Multiple Tarkov game modes.
- Adjustable API request rate.
- Built-in command manual.
- Improved error handling and database resource management.

---

## Usage

When FleaPulse starts, you will be presented with the command-line interface:

```
███████╗██╗     ███████╗ █████╗ ██████╗ ██╗   ██╗██╗     ███████╗███████╗
██╔════╝██║     ██╔════╝██╔══██╗██╔══██╗██║   ██║██║     ██╔════╝██╔════╝
█████╗  ██║     █████╗  ███████║██████╔╝██║   ██║██║     ███████╗█████╗
██╔══╝  ██║     ██╔══╝  ██╔══██║██╔═══╝ ██║   ██║██║     ╚════██║██╔══╝
██║     ███████╗███████╗██║  ██║██║     ╚██████╔╝███████╗███████║███████╗
╚═╝     ╚══════╝╚══════╝╚═╝  ╚═╝╚═╝      ╚═════╝ ╚══════╝╚══════╝╚══════╝

FleaPulse v1.1.0

Welcome To FleaPulse...

Type [ man ] to see a list of general commands.

Tarkov =>
```

To view the available commands:

```
Tarkov => man
```

On the first launch, run `pulse` to collect historical pricing data.

On subsequent launches, FleaPulse can reuse previously stored historical prices and retrieve the item information needed to calculate profits.

---

## Commands

### `man`

Displays the FleaPulse manual and a list of general commands.

```
Tarkov => man
```

### `pulse`

Collects historical flea market pricing data, stores it in SQLite, applies the historical price retention policy, and calculates potential profit opportunities.

```
Tarkov => pulse
```

Depending on the configured request rate, a full scan may take some time to complete.

Previously stored pricing records are retained between scans, while duplicate records are prevented from being inserted.

### `profits`

Displays a list of potentially profitable items.

```
Tarkov => profits
```

If historical pricing data already exists in the database and startup calculations complete successfully, this command can be used without running `pulse` first.

Run `pulse` to refresh historical pricing data and recalculate potential profits.

### `items`

Searches for essential information about each item, such as its ID, name, and type.

```
Tarkov => items
```

### `flea`

Searches for a specified item and returns its pricing history.

```
Tarkov => flea
```

### `mode`

Displays the current game mode and allows you to change it.

```
Tarkov => mode
```

Available game modes:

```
pve
regular
pvp-season
```

### `rate`

Displays and allows you to change the API request rate in milliseconds.

```
Tarkov => rate
```

Example request delays:

```
50ms
100ms
250ms
500ms
1000ms
```

A lower value results in requests being made more frequently, while a higher value increases the delay between requests.

If FleaPulse encounters frequent network errors or API rate limiting, increasing the delay may improve reliability.

### `kill`

Terminates FleaPulse.

```
Tarkov => kill
```

Historical pricing data stored in SQLite remains available for future sessions.

---

## Basic Workflow

### First Launch

```
Tarkov => mode
Tarkov => rate
Tarkov => pulse
Tarkov => profits
```

1. Select the desired Tarkov game mode.
2. Configure the API request rate if necessary.
3. Run `pulse` to collect, store, and analyze historical pricing data.
4. Run `profits` to view potential trader flips.

### Returning Users

```
Tarkov => profits
```

When historical pricing data already exists, FleaPulse can calculate profits during startup without requiring another full historical price scan.

To refresh the stored pricing data:

```
Tarkov => pulse
Tarkov => profits
```

An internet connection is still required to retrieve item information and trader pricing data.

---

## How Profit Is Calculated

FleaPulse retrieves historical minimum flea market prices and stores them in a local SQLite database.

The average minimum price of each item is calculated directly within the database and compared against its trader sell price.

Conceptually:

```
Potential Profit = Trader Sell Price - Average Minimum Flea Price
```

For example:

```
Average minimum flea price:  45,000 RUB
Trader sell price:           52,000 RUB
Potential profit:             7,000 RUB
```

In this example, purchasing the item for approximately `45,000 RUB` and selling it to the trader for `52,000 RUB` represents a potential profit of `7,000 RUB`.

Because FleaPulse analyzes historical pricing data, the item may not currently be available at the calculated flea market price.

---

## Database Storage

Starting with v1.1.0, FleaPulse uses SQLite to persist item information and historical flea market prices.

The database is stored locally in:

```
fleapulse.db
```

SQLite is embedded directly into the application, eliminating the need for an external database server.

### Database Structure

FleaPulse currently uses two primary tables:

| Table | Purpose |
|---|---|
| `items` | Stores item identifiers and names. |
| `prices` | Stores historical minimum flea market prices and their timestamps. |

Historical price records are associated with their respective items through unique item identifiers.

### Duplicate Prevention

Each historical price record is identified by a combination of:

- Item ID
- Recorded timestamp

A composite uniqueness constraint prevents the same historical price observation from being inserted multiple times.

This allows FleaPulse to perform repeated market scans without unnecessarily duplicating previously collected records.

### Historical Price Retention

FleaPulse retains a maximum of **10 historical price records per item** after each successful retention operation.

After collecting historical pricing data, FleaPulse:

1. Groups historical records by item ID.
2. Orders records from newest to oldest.
3. Assigns a row number to each record using a SQL window function.
4. Removes records exceeding the 10-record retention limit.
5. Calculates average minimum prices using the remaining records.

The retention policy helps prevent unnecessary database growth while keeping profit calculations focused on recent historical pricing data.

Unlike a strictly time-based retention policy, record-based retention allows historical data to remain available even when new pricing observations are temporarily unavailable.

### Data Persistence

Historical pricing data remains available after FleaPulse is closed.

Deleting `tarkov.db` will remove locally stored item information and historical pricing records. FleaPulse will initialize a new database the next time it starts.

---

## Application Architecture

FleaPulse separates data collection, database operations, and profit calculations into individual components.

### Price Collection Pipeline

```
Tarkov Community API
        |
        v
Collect Item and Trader Data
        |
        v
Collect Historical Flea Prices
        |
        v
Store Prices in SQLite
        |
        v
Apply Historical Retention Policy
        |
        v
Calculate Average Minimum Prices
        |
        v
Calculate Potential Profits
        |
        v
Display Results Through CLI
```

### Startup Pipeline

```
Initialize SQLite Database
        |
        v
Check for Existing Historical Prices
        |
        +----------------------+
        |                      |
    Data Exists            No Data
        |                      |
        v                      |
Populate Item Cache            |
        |                      |
        v                      |
Calculate Profits              |
        |                      |
        +----------------------+
        |
        v
Start Interactive CLI
```

Historical pricing data is persisted in SQLite, while item information required for trader profit calculations is currently cached in memory.

The application reuses a shared database handle and propagates errors between operations to prevent subsequent calculations from continuing when a required operation fails.

---

## Historical Pricing

FleaPulse uses recorded flea market pricing data rather than guaranteeing real-time flea market listings.

Because flea market prices can change, results should be treated as potential opportunities rather than guaranteed trades.

FleaPulse is intended to help identify items that may be worth:

- Watching on the flea market.
- Searching for during raids.
- Comparing against trader prices.
- Investigating for potential profit opportunities.

Previously stored historical data may become outdated. Run `pulse` periodically to refresh pricing information.

---

## API Request Rate

FleaPulse allows users to adjust the delay between API requests.

This can be useful if network conditions or API availability change.

For example:

```
50ms
```

Makes requests more frequently than:

```
500ms
```

If FleaPulse encounters frequent network errors or rate limiting, increasing the delay between requests may help.

Persistent database storage also reduces the need to perform full historical price scans every time the application starts.

Please avoid placing unnecessary load on the API service.

---

## Building From Source

If you prefer to build FleaPulse yourself, you will need Go installed.

Check your Go installation:

```
go version
```

Clone the repository:

```
git clone https://github.com/Rllopez0410/FleaPulse.git
```

Enter the project directory:

```
cd FleaPulse
```

Download the required dependencies:

```
go mod download
```

Run directly from source:

```
go run .
```

Or build the application:

```
go build
```

SQLite is provided through a Go database driver, so a separate SQLite installation is not required.

---

## Data Source

FleaPulse uses data provided by the [tarkov.dev](https://tarkov.dev/) community API.

Market information retrieved through the API may occasionally be delayed, incomplete, or unavailable.

FleaPulse is not affiliated with tarkov.dev, Battlestate Games, or Escape from Tarkov.

---

## Built With

- **Go** — Application development and business logic.
- **SQLite** — Embedded relational database and persistent storage.
- **database/sql** — Go standard library database interface.
- **modernc.org/sqlite** — Pure Go SQLite database driver.
- **net/http** — HTTP client and API communication.
- **encoding/json** — JSON parsing and deserialization.
- **SQL** — Data aggregation, duplicate prevention, and historical price retention.
- **Git** — Version control and release management.

### Technical Concepts

- REST API consumption.
- Relational database design.
- SQL aggregate functions.
- SQL window functions.
- Composite uniqueness constraints.
- Parameterized SQL queries.
- Persistent data storage.
- In-memory caching.
- Database connection management.
- Error propagation.
- Separation of concerns.
- Interactive command-line interfaces.

---

## Project Status

FleaPulse is an actively developed project.

Version 1.1.0 introduces persistent database storage and moves historical price aggregation and retention into SQLite, reducing the application's dependency on in-memory historical pricing data.

Future improvements may include:

- Persistent trader pricing data.
- Further reduction of in-memory cache dependencies.
- Improved database query performance.
- Additional market analysis tools.
- Improved error handling and recovery.
- Expanded historical pricing statistics.

---

## Release History

### v1.1.0 — Database Integration Update

Introduces persistent historical pricing storage and improvements to the application's data processing architecture.

Highlights include:

- Embedded SQLite database integration.
- Automatic database initialization.
- Persistent item and historical pricing storage.
- Duplicate historical price prevention using composite uniqueness constraints.
- Automatic retention of the 10 most recent historical price records per item.
- SQL-based average minimum price calculations.
- Refactored profit calculation logic.
- Automatic profit calculation at startup when historical data exists.
- Shared database handle management.
- Improved error handling and propagation.
- Reduced dependency on in-memory historical pricing data.

### v1.0.0 — Initial Stable Release

First stable release of FleaPulse.

Highlights include:

- Flea market price scanning.
- Historical price analysis.
- Trader profit calculations.
- Profitable item discovery.
- Multiple game mode support.
- Configurable API request rate.
- Interactive CLI and built-in manual.
- Precompiled Windows, Linux, and Intel macOS releases.

---

## Disclaimer

FleaPulse is an unofficial community project.

It is not affiliated with, endorsed by, or associated with Battlestate Games.

Escape from Tarkov and related names, trademarks, and assets are property of their respective owners.

FleaPulse does not guarantee flea market prices, trader profits, or item availability.
