# Lighthouse, /orders, mobile, simulated throttling (median of 3)

- LCP: 4.9 s (LCP element: the first order row, rendered after /api/orders returns)
- TBT: 140 ms
- CLS: 0.03
- Total byte weight: 412 KB, JS: 96 KB

Top opportunities:

- Reduce the impact of third-party code: widget.chatdesk.example, 310 ms main-thread blocking
- Eliminate render-blocking resources: loader.js, est. savings 280 ms
