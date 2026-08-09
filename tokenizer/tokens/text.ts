import { IToken } from "../model";

export const createTextToken = (text: string): IToken => {
    return { tokenType: 'text', instance: { text } };
}
