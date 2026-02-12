import { comparePrimitives } from "./comparePrimitives";

export type TEqualitars = Record<string, unknown> | Array<unknown>;

export const compareObjects = (obj1: TEqualitars, obj2: TEqualitars): boolean => {
    const keys1 = Object.keys(obj1);
    const keys2 = Object.keys(obj2);

    if(keys1.length !== keys2.length) {
        return false;
    }

    return keys1.every((k1: string) => {
        const v1 = (<any>obj1)[k1];
        const v2 = (<any>obj2)[k1];
        const t1 = typeof v1;
        const t2 = typeof v2;

        if(t1 === 'function') {
            console.log('isObjectEqual', 'doesn\'t support type "function"');

            return false;
        }
        
        if(t1 !== t2) return false;

        if(t1 !== 'object' && t1 !== 'symbol') {
            return comparePrimitives(v1, v2);
        }

        return compareObjects(<TEqualitars>v1, <TEqualitars>v2);
    })
}
