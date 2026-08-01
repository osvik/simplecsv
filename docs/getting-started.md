---
layout: default
title: Getting started
description: Install simplecsv and build a small Go command-line CSV transform.
---

<section class="page-hero">
  <div class="shell">
    <p class="eyebrow">Start here</p>
    <h1>From CSV file to useful command.</h1>
    <p class="lede">Install one package, read a file, compose a few field-first operations, and write a result. The library stays out of your CLI framework and lets your program own the interface.</p>
  </div>
</section>

<section class="page-content">
  <div class="shell content-layout">
    <article class="prose">
      <h2 id="install">Install</h2>
      <p>Use the module directly in a Go project:</p>

{% highlight bash %}
go get github.com/osvik/simplecsv
{% endhighlight %}

      <p>Then import it where your command reads or transforms CSV data:</p>

{% highlight go %}
import "github.com/osvik/simplecsv"
{% endhighlight %}

      <h2 id="your-first-transform">Your first transform</h2>
      <p>This complete program keeps active adults, selects the columns that belong in the export, and writes a new file.</p>

{% highlight go %}
package main

import (
    "log"
    "strconv"

    "github.com/osvik/simplecsv"
)

func main() {
    input, err := simplecsv.ReadCsvFileE("people.csv")
    if err != nil {
        log.Fatal(err)
    }

    active, ok := input.Where("status", "active")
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
        log.Fatal("could not select fields")
    }

    if err := output.WriteCsvFileE("active-adults.csv"); err != nil {
        log.Fatal(err)
    }
}
{% endhighlight %}

      <h2 id="use-streams-for-unix-style-tools">Use streams for Unix-style tools</h2>
      <p>File helpers are convenient, but simplecsv also reads from any <code>io.Reader</code> and writes to any <code>io.Writer</code>. That makes stdin and stdout natural command-line interfaces.</p>

{% highlight go %}
package main

import (
    "log"
    "os"

    "github.com/osvik/simplecsv"
)

func main() {
    input, err := simplecsv.ReadCsv(os.Stdin, ',')
    if err != nil {
        log.Fatal(err)
    }

    output, ok := input.WhereFold("status", "active")
    if !ok {
        log.Fatal("status field not found")
    }

    if err := output.WriteTo(os.Stdout, ','); err != nil {
        log.Fatal(err)
    }
}
{% endhighlight %}

      <h2 id="three-rules-worth-remembering">Three rules worth remembering</h2>
      <ol class="step-list">
        <li><strong>Row zero is the header.</strong><span>Data rows start at index 1. Prefer <code>*ByField</code>, <code>Where</code>, and <code>FilterByField</code> so header arithmetic stays out of your program.</span></li>
        <li><strong>Cells are strings.</strong><span>Convert at the edge of the operation with <code>strconv</code>. Storage remains a predictable <code>string</code> model.</span></li>
        <li><strong>Transformations return copies.</strong><span>Methods such as <code>Where</code>, <code>SortByField</code>, and <code>GroupBy</code> do not mutate their receiver or share row slices.</span></li>
      </ol>

      <div class="notice">
        <strong>Need reasons instead of booleans?</strong>
        <p>Use error-returning variants such as <code>JoinE</code>, <code>GroupByE</code>, <code>ConcatE</code>, and <code>ConcatByNameE</code>. The original boolean APIs remain available for short scripts.</p>
      </div>

      <h2 id="next-steps">Next steps</h2>
      <p>Pick a workflow and copy the smallest recipe that matches it:</p>
      <p><a href="{{ '/recipes/' | relative_url }}">Browse recipes -&gt;</a></p>
    </article>

    <aside class="side-nav" aria-label="Getting started sections">
      <span class="side-nav-label">On this page</span>
      <a href="#install">Install</a>
      <a href="#your-first-transform">Your first transform</a>
      <a href="#use-streams-for-unix-style-tools">Use streams</a>
      <a href="#three-rules-worth-remembering">Three rules</a>
      <a href="#next-steps">Next steps</a>
    </aside>
  </div>
</section>
