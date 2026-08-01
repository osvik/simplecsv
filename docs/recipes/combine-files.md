---
layout: default
title: Join and concatenate CSV files
description: Join related CSV files by field name or stack monthly exports with simplecsv.
---

<section class="page-hero">
  <div class="shell">
    <p class="eyebrow">Recipe 02 / combine</p>
    <h1>Bring files together without a database.</h1>
    <p class="lede">Use a join when rows describe related things. Use concat when files describe the same thing over time. Both keep the result as an ordinary SimpleCsv you can continue transforming.</p>
  </div>
</section>

<section class="page-content">
  <div class="shell content-layout">
    <article class="prose">
      <h2 id="join-related-files">Join related files</h2>
      <p>Suppose <code>customers.csv</code> has <code>id</code> and <code>name</code>, while <code>orders.csv</code> has <code>customer_id</code> and <code>amount</code>. Join them without renaming either key.</p>

{% highlight go %}
package main

import (
    "log"

    "github.com/osvik/simplecsv"
)

func main() {
    customers, err := simplecsv.ReadCsvFileE("customers.csv")
    if err != nil {
        log.Fatal(err)
    }

    orders, err := simplecsv.ReadCsvFileE("orders.csv")
    if err != nil {
        log.Fatal(err)
    }

    enriched, err := customers.JoinE(orders, "id", "customer_id")
    if err != nil {
        log.Fatal(err)
    }

    if err := enriched.WriteCsvFileE("orders-with-customers.csv"); err != nil {
        log.Fatal(err)
    }
}
{% endhighlight %}

      <p>The result keeps all columns from the left CSV, then adds the right CSV columns except its join key. Header collisions are rejected instead of producing ambiguous output.</p>

      <h3 id="join-variants">Pick the join shape</h3>
      <ul>
        <li><code>Join</code> keeps only matching rows.</li>
        <li><code>LeftJoin</code> keeps every left row and pads unmatched right fields with empty strings.</li>
        <li><code>RightJoin</code> keeps every right row.</li>
        <li><code>FullJoin</code> keeps every row from both sides.</li>
      </ul>
      <p>Duplicate keys produce the full cartesian product for those keys, which makes one-to-many exports explicit rather than silently dropping rows.</p>

      <h2 id="join-composite-keys">Join on composite keys</h2>
      <p>For keys such as country plus SKU, use <code>JoinOn</code>. The library uses a length-prefixed key internally, so separators inside values cannot create collisions.</p>

{% highlight go %}
joined, ok := inventory.JoinOn(
    prices,
    []string{"country", "sku"},
    []string{"market", "product_code"},
)
if !ok {
    log.Fatal("could not join inventory and prices")
}
{% endhighlight %}

      <h2 id="stack-same-schema-files">Stack same-schema files</h2>
      <p>For monthly exports with the same headers and order, use <code>ConcatE</code>:</p>

{% highlight go %}
jan, err := simplecsv.ReadCsvFileE("sales-2026-01.csv")
if err != nil {
    log.Fatal(err)
}
feb, err := simplecsv.ReadCsvFileE("sales-2026-02.csv")
if err != nil {
    log.Fatal(err)
}

all, err := simplecsv.ConcatE(jan, feb)
if err != nil {
    log.Fatal(err)
}
{% endhighlight %}

      <p>If vendors add or reorder fields between files, use <code>ConcatByNameE</code>. It aligns cells by header name, appends new headers in first-seen order, and pads missing fields with empty strings.</p>

{% highlight go %}
all, err := simplecsv.ConcatByNameE(jan, feb, march)
if err != nil {
    log.Fatal(err)
}
{% endhighlight %}

      <h2 id="side-by-side-columns">Glue aligned files side by side</h2>
      <p>When two exports are already in the same row order and have the same row count, <code>MergeColumns</code> combines their columns positionally. It does not guess how to pad mismatched row counts.</p>

      <p><a href="{{ '/recipes/' | relative_url }}">Back to all recipes -&gt;</a></p>
    </article>

    <aside class="side-nav" aria-label="Combine recipe sections">
      <span class="side-nav-label">On this page</span>
      <a href="#join-related-files">Join related files</a>
      <a href="#join-variants">Join variants</a>
      <a href="#join-composite-keys">Composite keys</a>
      <a href="#stack-same-schema-files">Stack files</a>
      <a href="#side-by-side-columns">Side by side</a>
    </aside>
  </div>
</section>
