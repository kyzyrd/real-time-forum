import { describe, it, expect } from 'vitest';
import { escapeHTML, formatDate } from '../utils.js';

describe('utils.js', () => {
    describe('escapeHTML', () => {
        it('escapes special characters', () => {
            const unsafe = '<script>alert("xss")</script> & " \'';
            const safe = '&lt;script&gt;alert(&quot;xss&quot;)&lt;/script&gt; &amp; &quot; &#039;';
            expect(escapeHTML(unsafe)).toBe(safe);
        });

        it('handles null and undefined', () => {
            expect(escapeHTML(null)).toBe("");
            expect(escapeHTML(undefined)).toBe("");
        });

        it('returns empty string for empty input', () => {
            expect(escapeHTML("")).toBe("");
        });
    });

    describe('formatDate', () => {
        it('formats a valid ISO date string', () => {
            const dateStr = '2023-10-27T10:30:00Z';
            // Note: testing with a specific date to avoid timezone issues if possible, 
            // but Date constructor in jsdom might use local time.
            // We'll check if it contains the basic components.
            const formatted = formatDate(dateStr);
            expect(formatted).toMatch(/^\d{4}-\d{2}-\d{2} \d{2}:\d{2}$/);
        });

        it('returns empty string for empty input', () => {
            expect(formatDate("")).toBe("");
            expect(formatDate(null)).toBe("");
        });

        it('returns "Invalid Date" for bad input', () => {
            expect(formatDate("not-a-date")).toBe("Invalid Date");
        });
    });
});
