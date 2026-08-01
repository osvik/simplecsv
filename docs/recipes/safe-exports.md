---
layout: default
title: Read and write safer CSV exports
description: Handle BOMs, delimiters, input limits, atomic writes, and spreadsheet formula injection with simplecsv.
---

<section class="page-hero">
  <div class="shell">
    <p class="eyebrow">Recipe 04 / operate</p>
    <h1>Make the boring edges dependable.</h1>
    <p class="lede">The transform is only half the job. simplecsv also covers the common edges around exported files: Windows BOMs, non-comma delimiters, bounded reads, atomic writes, and spreadsheet safety.</p>
  </div>
</section>

<section class="page-content">
  <div class="shell content-layout">
    <article class="prose">
      <h2 id="bounded-reads">Bound reads from untrusted input</h2>
      <p><code>ReadCsv</code> reads the complete input into memory. When the source is large or attacker-controlled, use <code>ReadCsvLimit</code>. The record limit includes the header row; a zero limit disables that limit.</p>

{% highlight go %}
file, err := os.Open("upload.csv")
if err != nil {
    log.Fatal(err)
}
defer file.Close()

input, err := simplecsv.ReadCsvLimit(
    file,
    ',',
    10000,              // maximum records, including the header
    10*1024*1024,       // maximum input bytes
)
if err != nil {
    log.Fatal(err)
}
{% endhighlight %}

      <h2 id="delimiters-and-boms">Accept real-world files</h2>
      <p>All reader and file APIs strip a UTF-8 BOM from the first cell of the first row. A header written by Excel as <code>\ufeffid</code> becomes the expected <code>id</code>. BOMs elsewhere are left as data.</p>
      <p>Pass a delimiter when a source uses semicolons or tabs:</p>

{% highlight go %}
input, err := simplecsv.ReadCsvFileComma("export.tsv", '\t')
if err != nil {
    log.Fatal(err)
}

if err := input.WriteCsvFileComma("clean.tsv", '\t'); err != nil {
    log.Fatal(err)
}
{% endhighlight %}

      <h2 id="spreadsheet-formula-injection">Protect spreadsheet users</h2>
      <p>CSV values beginning with <code>=</code>, <code>+</code>, <code>-</code>, <code>@</code>, tabs, or carriage returns can be interpreted as formulas by spreadsheet applications. The normal write methods preserve values exactly, so sanitization is opt-in.</p>

{% highlight go %}
safe := input.SanitizeFormulas()
if err := safe.WriteCsvFileE("spreadsheet-export.csv"); err != nil {
    log.Fatal(err)
}
{% endhighlight %}

      <p><code>SanitizeFormulas</code> returns an independent copy and prefixes risky cells with a single quote. That changes the stored CSV value, so use it when the output is intended for spreadsheet opening, not when exact byte-for-byte data is required.</p>

      <h2 id="atomic-writes">Write without truncating the destination</h2>
      <p><code>WriteCsvFile</code> and <code>WriteCsvFileE</code> write to a temporary file in the destination directory and rename it into place. A failed write does not leave a partially truncated destination. The resulting file uses mode <code>0600</code>.</p>

      <h2 id="stream-output">Stream to the next command</h2>
      <p>For Unix pipelines, write directly to stdout:</p>

{% highlight go %}
if err := result.WriteTo(os.Stdout, ','); err != nil {
    log.Fatal(err)
}
{% endhighlight %}

      <p><a href="{{ '/recipes/' | relative_url }}">Back to all recipes -&gt;</a></p>
    </article>

    <aside class="side-nav" aria-label="Safe exports recipe sections">
      <span class="side-nav-label">On this page</span>
      <a href="#bounded-reads">Bounded reads</a>
      <a href="#delimiters-and-boms">Delimiters and BOMs</a>
      <a href="#spreadsheet-formula-injection">Spreadsheet safety</a>
      <a href="#atomic-writes">Atomic writes</a>
      <a href="#stream-output">Stream output</a>
    </aside>
  </div>
</section>
