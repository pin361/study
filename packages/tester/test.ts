import { Equalitor } from "./core/equalitor";
import { Logger } from "./core/logger";
import { ITester } from "./test.interface";

export const t = <T>(testName = ''): ITester<T> => {
    const logger = new Logger(testName);

    return {
        expect(target: T): Equalitor<T> {
            return new Equalitor(target, logger);
        }
    };
}
