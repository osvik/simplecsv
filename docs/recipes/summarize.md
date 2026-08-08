---
layout: default
title: Group and summarize CSV data
description: Build grouped CSV reports with counts, sums, minimums, maximums, and stable sorting in simplecsv.
---

<section class="page-hero">
  <div class="shell">
    <p class="eyebrow">Recipe 03 / report</p>
    <h1>Answer the small questions without SQL.</h1>
    <p class="lede">Group detail rows into a compact report, keep the order predictable, and hand the result to the next command or a human. Aggregations stay deliberately small and explicit.</p>
  </div>
</section>

<section class="page-content">
  <div class="shell content-layout">
    <article class="prose">
      <h2 id="group-and-count">Group and count</h2>
      <p>For an orders file with <code>customer</code> and <code>amount</code>, produce one row per customer with an order count and total amount:</p>

{% highlight go %}
package main

import (
    "log"

    "github.com/osvik/simplecsv"
)

func main() {
    orders, err := simplecsv.ReadCsvFileE("orders.csv")
    if err != nil {
        log.Fatal(err)
    }

    report, err := orders.GroupByE(
        []string{"customer"},
        []simplecsv.Agg{
            {Op: simplecsv.AggCount, As: "orders"},
            {Field: "amount", Op: simplecsv.AggSum, As: "total_amount"},
        },
    )
    if err != nil {
        log.Fatal(err)
    }

    report, ok := report.SortByFields(
        []string{"total_amount", "customer"},
        []bool{false, true},
    )
    if !ok {
        log.Fatal("could not sort report")
    }

    if err := report.WriteCsvFileE("customer-summary.csv"); err != nil {
        log.Fatal(err)
    }
}
{% endhighlight %}

      <p>Groups appear in first-seen order before the optional sort. This makes an unsorted report stable and keeps output changes easy to understand.</p>

      <h2 id="available-aggregations">Available aggregations</h2>
      <div class="data-table-wrap">
        <table class="data-table">
          <thead>
            <tr>
              <th>Operation</th>
              <th>Behavior</th>
              <th>Field</th>
            </tr>
          </thead>
          <tbody>
            <tr>
              <td><code>AggCount</code></td>
              <td>Counts rows in the group.</td>
              <td>Ignored</td>
            </tr>
            <tr>
              <td><code>AggSum</code></td>
              <td>Adds values parsed with <code>strconv.ParseFloat</code>. Non-numeric cells count as zero.</td>
              <td>Required</td>
            </tr>
            <tr>
              <td><code>AggMin</code> / <code>AggMax</code></td>
              <td>Uses finite numeric values only. Empty when no finite value exists.</td>
              <td>Required</td>
            </tr>
            <tr>
              <td><code>AggFirst</code> / <code>AggLast</code></td>
              <td>Selects the first or last cell in group order.</td>
              <td>Required</td>
            </tr>
            <tr>
              <td><code>AggJoin</code></td>
              <td>Joins non-empty values with a comma.</td>
              <td>Required</td>
            </tr>
          </tbody>
        </table>
      </div>

      <h2 id="inspect-before-grouping">Inspect before grouping</h2>
      <p>Use <code>Distinct</code> when you need first-seen category values:</p>

{% highlight go %}
statuses, ok := orders.Distinct("status")
if !ok {
    log.Fatal("status field not found")
}
fmt.Println(statuses)
{% endhighlight %}

      <p>Use <code>ValueCounts</code> when the frequency table itself is the output:</p>

{% highlight go %}
counts, ok := orders.ValueCounts("status")
if !ok {
    log.Fatal("status field not found")
}
{% endhighlight %}

      <p>Use <code>FacetCount</code> when you need the counts as a map, e.g. for
      facet navigation. It is case-insensitive by default; use
      <code>FacetCountCaseSensitive</code> when case matters:</p>

{% highlight go %}
facet, ok := orders.FacetCount("status")
if !ok {
    log.Fatal("status field not found")
}
for status, n := range facet {
    fmt.Println(status, n)
}
{% endhighlight %}

      <h2 id="stable-report-order">Control report order</h2>
      <p><code>SortByFields</code> is stable and accepts one direction per field. An empty direction slice means ascending for every field.</p>

{% highlight go %}
sorted, ok := report.SortByFields(
    []string{"country", "city"},
    []bool{true, true},
)
{% endhighlight %}

      <p><a href="{{ '/recipes/' | relative_url }}">Back to all recipes -&gt;</a></p>
    </article>

    <aside class="side-nav" aria-label="Summarize recipe sections">
      <span class="side-nav-label">On this page</span>
      <a href="#group-and-count">Group and count</a>
      <a href="#available-aggregations">Aggregations</a>
      <a href="#inspect-before-grouping">Inspect first</a>
      <a href="#stable-report-order">Report order</a>
    </aside>
  </div>
</section>
