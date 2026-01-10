/**
 * @file utils.js
 * @description Centralized utility functions for formatting, validation, and data manipulation.
 */

//--------------------------------------------------------------------------------------|

/**
 * Escapes HTML special characters to prevent XSS attacks.
 * @param {string} unsafe - The unsafe string to escape.
 * @returns {string} The escaped safe string.
 */
export function escapeHTML(unsafe) {
    if (unsafe === null || unsafe === undefined) return "";
    return String(unsafe)
        .replace(/&/g, "&amp;")
        .replace(/</g, "&lt;")
        .replace(/>/g, "&gt;")
        .replace(/"/g, "&quot;")
        .replace(/'/g, "&#039;");
}

/**
 * Formats a date string into YYYY-MM-DD HH:MM format.
 * @param {string} dateStr - The ISO date string.
 * @returns {string} Formatted date string.
 */
export function formatDate(dateStr) {
    if (!dateStr) return "";
    const date = new Date(dateStr);
    if (isNaN(date.getTime())) return "Invalid Date";

    return date.getFullYear() + '-' +
        String(date.getMonth() + 1).padStart(2, '0') + '-' +
        String(date.getDate()).padStart(2, '0') + ' ' +
        String(date.getHours()).padStart(2, '0') + ':' +
        String(date.getMinutes()).padStart(2, '0');
}
