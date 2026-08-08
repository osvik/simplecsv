---
layout: default
title: API map
description: A practical map of simplecsv APIs grouped by the job they solve.
---

<section class="page-hero">
  <div class="shell">
    <p class="eyebrow">The toolbox</p>
    <h1>Find the operation by the job.</h1>
    <p class="lede">This is a working map, not a wall of signatures. Use it to choose the next operation, then open the complete Go documentation for exact types and behavior.</p>
  </div>
</section>

<section class="page-content">
  <div class="shell content-layout">
    <article class="prose">
      <h2 id="read-and-write">Read and write</h2>
      <div class="api-grid">
        <div class="api-card">
          <h3>Read</h3>
          <ul>
            <li><code>ReadCsv</code></li>
            <li><code>ReadCsvFile</code></li>
            <li><code>ReadCsvFileE</code></li>
            <li><code>ReadCsvFileComma</code></li>
            <li><code>ReadCsvLimit</code></li>
          </ul>
        </div>
        <div class="api-card">
          <h3>Write</h3>
          <ul>
            <li><code>WriteCsvFile</code></li>
            <li><code>WriteCsvFileE</code></li>
            <li><code>WriteCsvFileComma</code></li>
            <li><code>WriteTo</code></li>
            <li><code>SanitizeFormulas</code></li>
          </ul>
        </div>
      </div>

      <h2 id="inspect-and-walk">Inspect and walk rows</h2>
      <div class="api-grid">
        <div class="api-card">
          <h3>Headers and cells</h3>
          <ul>
            <li><code>GetHeaders</code></li>
            <li><code>GetHeader</code></li>
            <li><code>GetHeaderPosition</code></li>
            <li><code>GetCell</code></li>
            <li><code>GetCellByField</code></li>
            <li><code>GetRowAsMap</code></li>
          </ul>
        </div>
        <div class="api-card">
          <h3>Data rows</h3>
          <ul>
            <li><code>GetNumberDataRows</code></li>
            <li><code>GetDataRows</code></li>
            <li><code>EachDataRow</code></li>
            <li><code>Head</code></li>
            <li><code>Tail</code></li>
            <li><code>SliceRows</code></li>
          </ul>
        </div>
      </div>

      <h2 id="filter-and-transform">Filter and transform</h2>
      <div class="api-grid">
        <div class="api-card">
          <h3>Filter and find</h3>
          <ul>
            <li><code>FilterByField</code></li>
            <li><code>Where</code></li>
            <li><code>WhereFold</code></li>
            <li><code>FilterRows</code></li>
            <li><code>FindInField</code></li>
            <li><code>MatchInField</code></li>
          </ul>
        </div>
        <div class="api-card">
          <h3>Cell and column transforms</h3>
          <ul>
            <li><code>GetColumnByField</code></li>
            <li><code>SetColumnByField</code></li>
            <li><code>MapColumnByField</code></li>
            <li><code>FillColumnByField</code></li>
            <li><code>ReplaceInField</code></li>
            <li><code>TrimSpace</code></li>
          </ul>
        </div>
      </div>

      <h2 id="shape-and-deduplicate">Shape and deduplicate</h2>
      <div class="api-grid">
        <div class="api-card">
          <h3>Shape</h3>
          <ul>
            <li><code>OnlyThisFields</code></li>
            <li><code>RenameHeader</code></li>
            <li><code>RenameHeaders</code></li>
            <li><code>AddEmptyColumnAt</code></li>
            <li><code>AddColumnByField</code></li>
            <li><code>AddComputedColumn</code></li>
            <li><code>MoveColumn</code></li>
            <li><code>SplitField</code></li>
            <li><code>CombineFields</code></li>
          </ul>
        </div>
        <div class="api-card">
          <h3>Unique values and rows</h3>
          <ul>
            <li><code>Unique</code></li>
            <li><code>UniqueByFields</code></li>
            <li><code>Distinct</code></li>
            <li><code>ValueCounts</code></li>
            <li><code>FacetCount</code></li>
            <li><code>FacetCountCaseSensitive</code></li>
            <li><code>SortByField</code></li>
            <li><code>SortByFields</code></li>
          </ul>
        </div>
      </div>

      <h2 id="combine-and-report">Combine and report</h2>
      <div class="api-grid">
        <div class="api-card">
          <h3>Combine</h3>
          <ul>
            <li><code>AppendRows</code></li>
            <li><code>Concat</code></li>
            <li><code>ConcatByName</code></li>
            <li><code>MergeColumns</code></li>
            <li><code>Join</code></li>
            <li><code>LeftJoin</code></li>
            <li><code>RightJoin</code></li>
            <li><code>FullJoin</code></li>
            <li><code>JoinOn</code></li>
          </ul>
        </div>
        <div class="api-card">
          <h3>Report and compare</h3>
          <ul>
            <li><code>GroupBy</code></li>
            <li><code>GroupByE</code></li>
            <li><code>DiffByKey</code></li>
            <li><code>OrIndex</code></li>
            <li><code>AndIndex</code></li>
            <li><code>NotIndex</code></li>
          </ul>
        </div>
      </div>

      <h2 id="common-pattern">The common pattern</h2>
      <p>Most scripts can stay close to this shape:</p>

{% highlight go %}
input, err := simplecsv.ReadCsvFileE("input.csv")
if err != nil {
    log.Fatal(err)
}

result, ok := input.Where("status", "active")
if !ok {
    log.Fatal("status field not found")
}

result, ok = result.OnlyThisFields([]string{"id", "name"})
if !ok {
    log.Fatal("could not select fields")
}

if err := result.WriteCsvFileE("output.csv"); err != nil {
    log.Fatal(err)
}
{% endhighlight %}

      <p>For exact signatures and the complete package documentation, open <a href="https://pkg.go.dev/github.com/osvik/simplecsv">simplecsv on pkg.go.dev</a>. The <a href="https://github.com/osvik/simplecsv/blob/main/README.md">repository README</a> contains the longer API-oriented reference.</p>
    </article>

    <aside class="side-nav" aria-label="API sections">
      <span class="side-nav-label">On this page</span>
      <a href="#read-and-write">Read and write</a>
      <a href="#inspect-and-walk">Inspect and walk</a>
      <a href="#filter-and-transform">Filter and transform</a>
      <a href="#shape-and-deduplicate">Shape and deduplicate</a>
      <a href="#combine-and-report">Combine and report</a>
      <a href="#common-pattern">Common pattern</a>
    </aside>
  </div>
</section>
