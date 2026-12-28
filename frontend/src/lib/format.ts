export function formatDateTime(value: string): string {
    const date = new Date(value);
    if (Number.isNaN(date.getTime()) || date.getFullYear() < 2000) return 'Never';
    const pad = (part: number): string => String(part).padStart(2, '0');
    return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}`;
}

function plural(value: number, unit: string): string {
    return `${value} ${unit}${value === 1 ? '' : 's'} ago`;
}

/**
 * Compact relative time with the largest single unit only. Extra detail such as
 * minutes inside an hour is deliberately truncated rather than appended.
 */
export function formatRelativeTime(value: string, now: number = Date.now()): string {
    const date = new Date(value);
    const timestamp = date.getTime();
    if (Number.isNaN(timestamp) || date.getFullYear() < 2000) return 'Never';

    const seconds = Math.floor(Math.max(0, now - timestamp) / 1000);
    if (seconds < 60) return 'Just now';

    const minutes = Math.floor(seconds / 60);
    if (minutes < 60) return plural(minutes, 'minute');

    const hours = Math.floor(minutes / 60);
    if (hours < 24) return plural(hours, 'hour');

    const days = Math.floor(hours / 24);
    if (days < 7) return plural(days, 'day');

    if (days < 30) return plural(Math.floor(days / 7), 'week');

    if (days < 365) return plural(Math.floor(days / 30), 'month');

    return plural(Math.floor(days / 365), 'year');
}

export function formatVersion(value: string): string {
    return value.replace(/^v/i, '');
}
