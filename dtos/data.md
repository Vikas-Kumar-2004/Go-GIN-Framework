What is Database Seeding?
Database seeding is the process of populating a database with an initial set of data. In your project, it’s not just inserting a few test rows; it is generating a massive, realistic, production-like ecosystem so you can thoroughly test the frontend, edge cases, and performance without manually creating data.

Step 1: The Entry Point (cmd/seed/main.go)
This file is the trigger. When you run go run cmd/seed/main.go:

It connects to your PostgreSQL database using pgxpool (checking your .env for DATABASE_URL).
It prints out a summary of what it's about to do.
It hands control over to the main seeding logic by calling seed.Run(pool).
Once finished, it prints out the default login credentials so you know how to log into the UI.
Step 2: The Core Logic (seed/seed.go)
This is a massive ~1400 line file that systematically builds a fake supply chain ecosystem from the ground up. Here is exactly how seed.Run() executes:

1. The "Wipe and Reset" Phase (Idempotency)
Before it inserts anything, it calls the truncate(pool) function.

It temporarily disables Row Level Security (RLS) so the script can modify all tenant data at once.
It runs a massive TRUNCATE TABLE ... RESTART IDENTITY CASCADE command. This completely empties every single table in your database safely.
Why? This makes the script idempotent. You can run it 100 times in a row, and you will always end up with a fresh, predictable database without duplicate key errors.
2. Seeding Buyers (Tenants)
It inserts 4 fixed companies (Urban Harvest, DeliverIT, FreshMart, Buildify) with fixed UUIDs.

3. Seeding Internal Users (Personas)
It loops through 24 realistic "personas" (e.g., Procurement Manager, Accounts Payable, Warehouse Guard, Legal) and creates a user account for each of the 4 buyers.

It uses golang.org/x/crypto/bcrypt to hash the default password (password123) so the login system works identically to production.
4. Seeding Sellers & Companies
It contains massive lists of fake company names (e.g., "Acme Fresh Farms", "FastTrack Couriers") categorized by industry (Food, IT, Manpower).

It loops through these, generating exactly 15-character GSTINs and 10-character PANs.
It creates "Seller Admin" login accounts for over 500 companies.
5. Seeding Compliance Documents (Edge Case Testing)
This is a highly advanced part of the seeder. It doesn't just create random documents; it specifically crafts documents to test your UI filters and alerts:

Documents that expired exactly 1 day ago, 30 days ago, or a year ago.
Documents that expire tomorrow (to test your UI's urgent expiry alerts).
Documents marked as verified, pending, and rejected.
6. Seeding the Core Business Flow
Because a supply chain is relational, it has to seed things in a very specific order. It passes the IDs from the previous steps downward:

RFQs (Requests for Quotation): Creates ~1040 RFQs. For the "open" ones, it dynamically generates 4 competing fake bids from the sellers it created earlier.
Purchase Orders (POs): Creates POs linking the Buyers and Sellers. It randomly assigns them statuses (draft, confirmed, partially_delivered) and generates random total amounts.
GRNs (Goods Receipt Notes): Looks at the confirmed POs and generates GRNs to simulate trucks arriving at the warehouse. It even fakes "rejected quantities" to simulate bad batches of food.
Invoices & Payments: Generates invoices based on the accepted GRNs and marks some as fully paid, partially paid, or disputed.
How it talks to the database
Instead of using complex ORMs for the seeder, the author wrote a helper function func x(pool *pgxpool.Pool, sql string, args ...interface{}). It uses raw, highly-optimized SQL INSERT statements so it can blast thousands of rows into the database in seconds.