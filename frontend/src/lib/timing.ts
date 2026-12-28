const MIN_BUSY_MS = 280;

/**
 * Keeps a busy state visible long enough to register visually. Call it in a
 * `finally` block before clearing the busy flag; already slow actions return
 * immediately.
 */
export async function ensureMinimumBusy(startedAt: number, minimumMs = MIN_BUSY_MS): Promise<void> {
    const elapsed = performance.now() - startedAt;
    if (elapsed < minimumMs) {
        await new Promise<void>(resolve => setTimeout(resolve, minimumMs - elapsed));
    }
}
