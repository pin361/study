
import { compareObjects, TEqualitars } from "../comparators";
import { Logger } from "./logger";

export class Equalitor<T> {
    private readonly target: T;
    private readonly logger: Logger;

    constructor(target: T, logger: Logger) {
        this.target = target;
        this.logger = logger;
    }

    toEqual(value: T): boolean {
        const result = this.target === value;

        this.logger.logResult(result);

        return result;
    }

    toDeepEqual(value: TEqualitars): boolean {
        const result = compareObjects(<TEqualitars>this.target, value);

        this.logger.logResult(result);

        return result;
    }
}