/** firstSentence is a text up to the end of its first sentence, which says what a thing does. */
export const firstSentence = (text: string) => text.match(/^.+?[.!?](?=\s|$)/s)?.[0] ?? text
