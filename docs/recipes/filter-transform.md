---
layout: default
title: Filter and transform a CSV
description: Filter CSV rows by field, normalize values, select columns, and write a focused export with simplecsv.
---

<section class="page-hero">
  <div class="shell">
    <p class="eyebrow">Recipe 01 / filter</p>
    <h1>Keep the rows that matter.</h1>
    <p class="lede">A practical detail export usually needs a little cleanup before it needs anything clever. Normalize a field, filter by names, parse a value only inside the predicate, then choose the output shape.</p>
  </div>
</section>

<section class="page-content">
  <div class="shell content-layout">
    <article class="prose">
      <h2 id="the-task">The task</h2>
      <p>Given a <code>people.csv</code> file, create an export containing active adults with only the fields a downstream tool needs.</p>

{% highlight text %}
id,name,status,age,notes
101, Ana ,ACTIVE,34,kept
102,Ben,paused,42,skip
103,Cleo,active,17,skip
{% endhighlight %}

      <h2 id="the-program">The program</h2>

{% highlight go %}
package main

import (
    "log"
    "strconv"
    "strings"

    "github.com/osvik/simplecsv"
)

func main() {
    input, err := simplecsv.ReadCsvFileE("people.csv")
    if err != nil {
        log.Fatal(err)
    }

    normalized, ok := input.MapColumnByField("status", func(value string, _ int) string {
        return strings.ToLower(strings.TrimSpace(value))
    })
    if !ok {
        log.Fatal("status field not found")
    }

    active, ok := normalized.Where("status", "active")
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

    output, ok := adults.OnlyThisFields([]string{"id", "name", "age"})
    if !ok {
        log.Fatal("could not select output fields")
    }

    output, ok = output.SortByField("name", true)
    if !ok {
        log.Fatal("name field not found")
    }

    if err := output.WriteCsvFileE("active-adults.csv"); err != nil {
        log.Fatal(err)
    }
}
{% endhighlight %}

      <p>Each operation returns a new CSV, so the original input remains available if the command later needs a second output.</p>

      <h2 id="choose-the-filter">Choose the filter</h2>
      <p>Use <code>Where</code> for exact equality:</p>

{% highlight go %}
active, ok := input.Where("status", "active")
{% endhighlight %}

      <p>Use <code>WhereFold</code> when capitalization varies:</p>

{% highlight go %}
active, ok := input.WhereFold("status", "active")
{% endhighlight %}

      <p>Use <code>FilterByField</code> when the rule needs parsing or more than one condition:</p>

{% highlight go %}
kept, ok := input.FilterByField("amount", func(value string) bool {
    amount, err := strconv.ParseFloat(value, 64)
    return err == nil && amount >= 100
})
{% endhighlight %}

      <h2 id="more-small-transforms">More small transforms</h2>
      <p>These compose with the same pattern:</p>
      <ul>
        <li><code>FillColumnByField</code> adds a constant default to every data cell.</li>
        <li><code>ReplaceInField</code> replaces exact known values without a regular expression.</li>
        <li><code>TrimSpace</code> trims every cell, including headers, and rejects duplicate headers created by trimming.</li>
        <li><code>UniqueByFields("email")</code> keeps the first row for each named key.</li>
        <li><code>AddComputedColumn</code> creates a field from a copy of the row map.</li>
      </ul>

      <p><a href="{{ '/recipes/' | relative_url }}">Back to all recipes -&gt;</a></p>
    </article>

    <aside class="side-nav" aria-label="Filter recipe sections">
      <span class="side-nav-label">On this page</span>
      <a href="#the-task">The task</a>
      <a href="#the-program">The program</a>
      <a href="#choose-the-filter">Choose the filter</a>
      <a href="#more-small-transforms">More transforms</a>
    </aside>
  </div>
</section>
