package io.envoyproxy.pgv;

/**
 * {@code EmailDisplayName} checks the display name that may come before an angle-bracketed
 * email address, as in {@code John Smith <john@example.com>}. It accepts an RFC 5322 phrase:
 * atoms (which may contain dots) and quoted strings, separated by spaces or tabs. Line breaks,
 * other control characters, and specials such as {@code ,} {@code ;} {@code :} {@code <} and
 * {@code @} outside quotes are rejected.
 */
final class EmailDisplayName {
    private static final String ATEXT_SPECIALS = "!#$%&'*+-/=?^_`{|}~.";

    private EmailDisplayName() {
        // Intentionally left blank.
    }

    static boolean isValid(final String name) {
        int i = 0;
        while (i < name.length()) {
            final char c = name.charAt(i);
            if (c == '"') {
                i = quotedStringEnd(name, i + 1);
                if (i < 0) {
                    return false;
                }
            } else if (c == ' ' || c == '\t' || isAtomChar(c)) {
                i++;
            } else {
                return false;
            }
        }
        return true;
    }

    // Returns the index just past the closing quote of a quoted string whose content starts at
    // start, or -1 if the quoted string is malformed.
    private static int quotedStringEnd(final String name, final int start) {
        int i = start;
        while (i < name.length()) {
            final char c = name.charAt(i);
            if (c == '"') {
                return i + 1;
            }
            if (c == '\\') {
                i++;
                if (i >= name.length() || !isQuotedPairChar(name.charAt(i))) {
                    return -1;
                }
            } else if (!isQuotedChar(c)) {
                return -1;
            }
            i++;
        }
        return -1;
    }

    private static boolean isAtomChar(final char c) {
        return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
                || ATEXT_SPECIALS.indexOf(c) >= 0 || isVisibleNonAscii(c);
    }

    // Text allowed inside a quoted string without a backslash: visible ASCII other than the
    // quote and backslash, space, tab, and visible non-ASCII characters.
    private static boolean isQuotedChar(final char c) {
        return c == ' ' || c == '\t' || c > ' ' && c < 0x7f && c != '"' && c != '\\' || isVisibleNonAscii(c);
    }

    // Text allowed after a backslash inside a quoted string.
    private static boolean isQuotedPairChar(final char c) {
        return c == ' ' || c == '\t' || c > ' ' && c < 0x7f || isVisibleNonAscii(c);
    }

    private static boolean isVisibleNonAscii(final char c) {
        return c > 0x7f && !Character.isISOControl(c) && !Character.isSpaceChar(c);
    }
}
