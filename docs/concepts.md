---
layout: default
title: Concepts and guarantees
description: Understand simplecsv's data model, invariants, immutable operations, and CSV safety behavior.
---

<section class="page-hero">
  <div class="shell">
    <p class="eyebrow">The mental model</p>
    <h1>Simple rules make scripts safer.</h1>
    <p class="lede">simplecsv deliberately keeps the data model small. Learn the few guarantees once, then compose transforms without guessing what a method did to the header or the original rows.</p>
  </div>
</section>

<section class="page-content">
  <div class="shell content-layout">
    <article class="prose">
      <h2 id="the-data-model">The data model</h2>
      <p>A <code>SimpleCsv</code> is a two-dimensional slice of strings:</p>

{% highlight go %}
type SimpleCsv [][]string
{% endhighlight %}

      <p>The first row is always the header row. A small file looks like this:</p>

{% highlight text %}
row 0: id, name, status
row 1: 101, Ana,  active
row 2: 102, Ben,  paused
{% endhighlight %}

      <h2 id="invariants">Invariants</h2>
      <div class="data-table-wrap">
        <table class="data-table">
          <thead>
            <tr>
              <th>Guarantee</th>
              <th>What it means in a CLI</th>
            </tr>
          </thead>
          <tbody>
            <tr>
              <td>Unique headers</td>
              <td>Name-based APIs always address exactly one column. Duplicate headers are rejected when reading, creating, or renaming.</td>
            </tr>
            <tr>
              <td>Uniform width</td>
              <td>Every row has the same number of cells as the header. Ragged input is rejected instead of silently shifting values.</td>
            </tr>
            <tr>
              <td>All strings</td>
              <td>Numbers, dates, and booleans stay strings in storage. Parse only inside the operation that needs a typed value.</td>
            </tr>
            <tr>
              <td>Copy-on-write</td>
              <td>Methods that change data return independent CSVs. Getters return copies, too, so callers cannot mutate internal rows by accident.</td>
            </tr>
          </tbody>
        </table>
      </div>

      <h2 id="field-first-apis">Field-first APIs</h2>
      <p>Column positions are useful at the lowest level, but most scripts should name the field they mean. These methods skip the header for you:</p>
      <div class="api-grid">
        <div class="api-card">
          <h3>Keep or remove</h3>
          <ul>
            <li><code>Where</code></li>
            <li><code>WhereFold</code></li>
            <li><code>FilterByField</code></li>
            <li><code>UniqueByFields</code></li>
          </ul>
        </div>
        <div class="api-card">
          <h3>Change values</h3>
          <ul>
            <li><code>MapColumnByField</code></li>
            <li><code>FillColumnByField</code></li>
            <li><code>ReplaceInField</code></li>
            <li><code>TrimSpace</code></li>
          </ul>
        </div>
        <div class="api-card">
          <h3>Build shape</h3>
          <ul>
            <li><code>OnlyThisFields</code></li>
            <li><code>RenameHeaders</code></li>
            <li><code>MoveColumn</code></li>
            <li><code>AddComputedColumn</code></li>
          </ul>
        </div>
        <div class="api-card">
          <h3>Inspect values</h3>
          <ul>
            <li><code>Distinct</code></li>
            <li><code>ValueCounts</code></li>
            <li><code>FacetCount</code></li>
            <li><code>GetColumnByField</code></li>
            <li><code>EachDataRow</code></li>
          </ul>
        </div>
      </div>

      <h2 id="case-sensitivity">Case sensitivity</h2>
      <p>Equality filters are explicit: <code>Where</code> is case-sensitive, while <code>WhereFold</code> uses case-insensitive equality. The older find and match methods are case-insensitive by default; use their <code>CaseSensitive</code> variants when exact matching matters.</p>

      <h2 id="safe-input-and-output">Safe input and output</h2>
      <p>Normal reads load the full CSV into memory, which keeps the API simple. For large or attacker-controlled input, use <code>ReadCsvLimit</code> with record and byte limits.</p>
      <p>Writes are atomic and use mode <code>0600</code>. Values are written verbatim by default. If output may be opened in a spreadsheet and contains untrusted values, call <code>SanitizeFormulas</code> before writing.</p>

{% highlight go %}
safe := input.SanitizeFormulas()
if err := safe.WriteCsvFileE("for-spreadsheet.csv"); err != nil {
    log.Fatal(err)
}
{% endhighlight %}

      <h2 id="errors">Booleans or errors</h2>
      <p>Short transforms often read cleanly with a result and an <code>ok</code> boolean:</p>

{% highlight go %}
filtered, ok := input.Where("status", "active")
{% endhighlight %}

      <p>When a failed field lookup or header collision needs to reach a user, use the selective error variants:</p>

{% highlight go %}
joined, err := customers.JoinE(orders, "id", "customer_id")
if err != nil {
    log.Fatal(err)
}
{% endhighlight %}

      <p>See the complete list on the <a href="{{ '/api/' | relative_url }}">API map</a>.</p>
    </article>

    <aside class="side-nav" aria-label="Concepts sections">
      <span class="side-nav-label">On this page</span>
      <a href="#the-data-model">The data model</a>
      <a href="#invariants">Invariants</a>
      <a href="#field-first-apis">Field-first APIs</a>
      <a href="#case-sensitivity">Case sensitivity</a>
      <a href="#safe-input-and-output">Safe input/output</a>
      <a href="#errors">Errors</a>
    </aside>
  </div>
</section>
