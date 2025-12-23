Step 1: The "Prober" (Lightweight HTTP)
You send a single GET request using Go's net/http with a custom User-Agent.

OG Check: Parse the <meta property="og:title" ...> tags using golang.org/x/net/html.

The "Good HTML" Guess: Check the Content-Length. If the page is 200KB of HTML, it likely has the data. If it’s 2KB and contains a <div id="root"></div>, it’s likely a heavy React/Vue app.

The Script Check: Search for <script id="__NEXT_DATA__"> or window.__INITIAL_STATE__. If these exist, the "JavaScript" data is actually sitting right there in JSON format inside the HTML.

Step 2: The "Analyzer" (Decision Logic)
This is a non-network step. A Goroutine takes the results from Step 1 and categorizes the URL:

Type A (Static): The data is in the HTML. Use a fast go-query worker.

Type B (Hydrated/JSON): It's a React site, but the data is in a script tag. Extract the JSON and parse.

Type C (Heavy JS): No data found. Send this to the Playwright Pool.

Step 3: The "Final Request" (Config-Driven)
This worker receives the "Category" and your Data Config (e.g., "I want the Price, SKU, and Description").
