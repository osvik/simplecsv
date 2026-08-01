---
layout: default
title: Recipes
description: Practical simplecsv examples for filtering, reshaping, combining, summarizing, and safely exporting CSV files.
---

<section class="page-hero">
  <div class="shell">
    <p class="eyebrow">Copy, adapt, ship</p>
    <h1>Common CSV jobs, in plain Go.</h1>
    <p class="lede">Each recipe starts with a real command-line workflow and uses the smallest set of simplecsv operations needed to finish it.</p>
  </div>
</section>

<section class="page-content">
  <div class="shell">
    <div class="recipe-grid">
      <a class="recipe-card" href="{{ '/recipes/filter-transform/' | relative_url }}">
        <span class="recipe-number">01 / FILTER</span>
        <div>
          <h2>Keep the rows that matter.</h2>
          <p>Filter by status, parse a numeric field, normalize a column, and write a smaller export.</p>
        </div>
        <span class="recipe-arrow">Open recipe -&gt;</span>
      </a>
      <a class="recipe-card" href="{{ '/recipes/combine-files/' | relative_url }}">
        <span class="recipe-number">02 / COMBINE</span>
        <div>
          <h2>Join or stack files.</h2>
          <p>Enrich one CSV from another, concatenate monthly exports, or align columns by name.</p>
        </div>
        <span class="recipe-arrow">Open recipe -&gt;</span>
      </a>
      <a class="recipe-card" href="{{ '/recipes/summarize/' | relative_url }}">
        <span class="recipe-number">03 / REPORT</span>
        <div>
          <h2>Summarize without SQL.</h2>
          <p>Group by one or more fields, count rows, sum amounts, and sort the resulting report.</p>
        </div>
        <span class="recipe-arrow">Open recipe -&gt;</span>
      </a>
      <a class="recipe-card" href="{{ '/recipes/safe-exports/' | relative_url }}">
        <span class="recipe-number">04 / OPERATE</span>
        <div>
          <h2>Make exports safer.</h2>
          <p>Handle BOMs and delimiters, bound untrusted reads, and sanitize values headed for spreadsheets.</p>
        </div>
        <span class="recipe-arrow">Open recipe -&gt;</span>
      </a>
    </div>

    <div class="prose" style="max-width: 760px; margin-top: 90px;">
      <h2>Which recipe should I start with?</h2>
      <p>If your tool has one input and one output, start with <a href="{{ '/recipes/filter-transform/' | relative_url }}">filter and transform</a>. If the value comes from multiple files, use <a href="{{ '/recipes/combine-files/' | relative_url }}">combine files</a> before shaping the result. If the output is a report rather than a detail export, go straight to <a href="{{ '/recipes/summarize/' | relative_url }}">summarize</a>.</p>
    </div>
  </div>
</section>
