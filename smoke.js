import http from 'k6/http';
import { check } from 'k6';

export default function () {
  const response = http.get('http://127.0.0.1:3333/api/quotes');
  check(response, {
    'quotes returns 200': (res) => res.status === 200,
    'quotes contains a nonempty array': (res) => {
      try {
        const quotes = res.json('quotes');
        return Array.isArray(quotes) && quotes.length > 0;
      } catch {
        return false;
      }
    },
  });
}
