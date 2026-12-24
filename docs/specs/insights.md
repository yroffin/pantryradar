# Spec: Insights

## Overview
- Over the last 90 days: average basket, shopping days per month (a history shorter than 90
  days is brought to its own length, 30 days at least), the 5 departments with the most
  spending. Purchases without department count together, as "Sans rayon".
- Spending of the last 6 calendar months, the current one included.

## Item
- Stock and rhythm (pantry.md), trend.
- Purchases and price are those of one product at a time, all its labels together, the usual one first.
  Stock, rhythm and trend are those of the family.
- Purchases of the 12 months up to today in Paris: number of shopping days and total quantity; for each
  day, its quantity and the days since the previous purchase of this product, even older than 12 months.
  Packages count as bought. When the product is sold by weight, or its quantities are not whole, they
  are told in packs of it, one pack being the median weight of its purchases.
- Products of the family, the most bought first, with their labels.
- Source of each label, for debugging: per retailer, its number of purchases, and the number and date of
  its last receipt. Computed from the receipts that count, never stored, and used for nothing else.
- Price: one unit, or one kilogram for weighed products. Prices of different products
  are never mixed.
- Every product bought has its price. Bought once, it shows that price and its date, without change
  nor curve. A curve needs two different days; it covers the whole history of the product.
- Each price tells its change since the previous purchase, in euros and in %. Two prices of one day are
  both told.
- The product the list asks for, if any.
