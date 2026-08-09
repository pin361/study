import { EUrlType, IToken } from "./model";

const createTextToken = (text: string): IToken => {
    return { tokenType: 'text', instance: { text } };
}

const createLinkToken = (name: string, url: string): IToken => {
    const urlType = url.match(/http[?:s]\/\//)?.length ? EUrlType.External : EUrlType.Inner;

    return { tokenType: 'link', instance: { name, url, urlType } };
}

// [external url](http://some.url)
// [inner url](/some/url)
// [inner url](./some/url)
export const parseTokens = (text: string): IToken[] => {
    const urlRegex = /((?<urlName>\[[^\]]+\])(?<url>\([^)]+\)))/gm;
    let lastIndex = 0;
    const tokens: IToken[] = [];

    for(const match of text.matchAll(urlRegex)) {
        if(!match.groups) {
            continue;
        }

        if(match.index > lastIndex) {
            const textBeforeMarkdown = text.slice(lastIndex, match.index);
            tokens.push(createTextToken(textBeforeMarkdown));
        }

        tokens.push(createLinkToken(match.groups.urlName, match.groups.url));

        lastIndex = match.index + match[0].length;
    }

    if(lastIndex < text.length) {
        const lastText = text.slice(lastIndex);
        tokens.push(createTextToken(lastText));
    }

    return tokens;
}


