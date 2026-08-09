import { TLinkToken } from "./link-token.interface";
import { TTextToken } from "./text-token.interface";
import { TTokenType } from "./token.const";

export interface IToken {
    tokenType: TTokenType;
    instance: TTextToken | TLinkToken;
}
