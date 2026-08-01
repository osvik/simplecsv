---
layout: default
title: CSV transforms for Go command-line tools
description: simplecsv is a small, immutable Go library for transforming, combining, and inspecting CSV files without a database.
body_class: home-page
---

<section class="hero">
  <div class="hero-copy">
    <p class="eyebrow">CSV transforms for Go CLIs</p>
    <h1>Turn messy CSVs into useful <span>tools.</span></h1>
    <p class="hero-lede">simplecsv gives small command-line programs a clear path from raw rows to filtered, reshaped, joined, and summarized output. No database. No query language. Just Go.</p>
    <div class="hero-actions">
      <a class="button button--primary" href="{{ '/getting-started/' | relative_url }}">Start building <span aria-hidden="true">-&gt;</span></a>
      <a class="button button--quiet" href="{{ '/recipes/' | relative_url }}">Browse recipes</a>
    </div>
    <div class="hero-meta" aria-label="Library highlights">
      <span>stdlib only</span>
      <span>immutable operations</span>
      <span>all cells are strings</span>
    </div>
  </div>

  <div class="hero-console" aria-label="A simplecsv command-line workflow">
    <div class="window-bar" aria-hidden="true">
      <span class="window-dot"></span>
      <span class="window-dot"></span>
      <span class="window-dot"></span>
      <span class="window-title">transform-people.go</span>
    </div>
    <pre class="terminal-code"><code><span class="prompt">$</span> go run . people.csv

<span class="comment">// read once</span>
<span class="command">people, _ := simplecsv.ReadCsvFileE(path)</span>

<span class="comment">// field-first transforms</span>
<span class="command">active, _ := people.Where("status", "active")</span>
<span class="command">summary, _ := active.GroupBy(...)</span>

<span class="comment">// write a useful result</span>
<span class="command">summary.WriteCsvFileE("report.csv")</span>

<span class="prompt">ok</span> 3,842 rows -&gt; 17 groups</code></pre>
  </div>
</section>

<section class="pipeline" aria-label="The simplecsv workflow">
  <div class="shell pipeline-track">
    <div class="pipeline-step">
      <span class="pipeline-number">01</span>
      <strong>Read</strong>
      <span>files or streams</span>
    </div>
    <div class="pipeline-step">
      <span class="pipeline-number">02</span>
      <strong>Transform</strong>
      <span>fields and rows</span>
    </div>
    <div class="pipeline-step">
      <span class="pipeline-number">03</span>
      <strong>Segment</strong>
      <span>filter and sort</span>
    </div>
    <div class="pipeline-step">
      <span class="pipeline-number">04</span>
      <strong>Combine</strong>
      <span>join and concat</span>
    </div>
    <div class="pipeline-step">
      <span class="pipeline-number">05</span>
      <strong>Report</strong>
      <span>group and write</span>
    </div>
  </div>
</section>

<section class="band band--soft">
  <div class="shell">
    <div class="section-heading">
      <div>
        <p class="eyebrow">Why simplecsv</p>
        <h2>Small surface. Serious invariants.</h2>
      </div>
      <p>CSV scripts tend to start small. simplecsv keeps them small while taking care of the row-index mistakes and schema surprises that make them brittle.</p>
    </div>

    <div class="feature-grid">
      <article class="feature-card">
        <span class="feature-index">01</span>
        <h3>Field names first</h3>
        <p>Say <code>Where("status", "active")</code>, not "find column 4 and remember the header."</p>
      </article>
      <article class="feature-card">
        <span class="feature-index">02</span>
        <h3>Never mutate by accident</h3>
        <p>Transform methods return independent CSVs. Build a pipeline without hidden changes to earlier values.</p>
      </article>
      <article class="feature-card">
        <span class="feature-index">03</span>
        <h3>All cells stay strings</h3>
        <p>Keep storage predictable. Parse numbers only where a filter, sort, or aggregate actually needs them.</p>
      </article>
      <article class="feature-card">
        <span class="feature-index">04</span>
        <h3>More than read and write</h3>
        <p>Join files, deduplicate rows, reshape columns, group values, and build reports without pulling in a database.</p>
      </article>
      <article class="feature-card">
        <span class="feature-index">05</span>
        <h3>Predictable failures</h3>
        <p>Unique headers and uniform row widths are enforced. Use <code>*E</code> variants when a useful error matters.</p>
      </article>
      <article class="feature-card">
        <span class="feature-index">06</span>
        <h3>Ready for real exports</h3>
        <p>Read delimiters and streams, handle BOMs, limit untrusted input, and sanitize spreadsheet-bound output.</p>
      </article>
    </div>
  </div>
</section>

<section class="band band--ink">
  <div class="shell split-section">
    <div class="section-heading">
      <p class="eyebrow">A useful first program</p>
      <h2>Readable enough to hand to your future self.</h2>
      <p>Most tools need the same sequence: load, keep the rows that matter, choose the output shape, and write it somewhere useful.</p>
      <div class="pill-list" aria-label="APIs used in this example">
        <span class="pill">ReadCsvFileE</span>
        <span class="pill">Where</span>
        <span class="pill">FilterByField</span>
        <span class="pill">OnlyThisFields</span>
      </div>
    </div>

    <div class="code-card">
{% highlight go %}
package main

import (
    "log"
    "strconv"

    "github.com/osvik/simplecsv"
)

func main() {
    people, err := simplecsv.ReadCsvFileE("people.csv")
    if err != nil {
        log.Fatal(err)
    }

    active, ok := people.Where("status", "active")
    if !ok {
        log.Fatal("status field not found")
    }

    adults, ok := active.FilterByField("age", func(value string) bool {
        age, err := strconv.Atoi(value)
        return err == nil && age >= 18
    })
    if !ok {
        log.Fatal("age field not found")
    }

    result, ok := adults.OnlyThisFields([]string{"id", "name", "age"})
    if !ok {
        log.Fatal("could not select output fields")
    }

    if err := result.WriteCsvFileE("active-adults.csv"); err != nil {
        log.Fatal(err)
    }
}
{% endhighlight %}
    </div>
  </div>
</section>

<section class="cta-band">
  <div class="shell cta-inner">
    <h2>Make the CSV utility you actually wanted.</h2>
    <div class="cta-actions">
      <a class="button button--dark" href="{{ '/getting-started/' | relative_url }}">Read the quickstart <span aria-hidden="true">-&gt;</span></a>
      <a class="button button--quiet" href="https://pkg.go.dev/github.com/osvik/simplecsv">Open package docs</a>
    </div>
  </div>
</section>
