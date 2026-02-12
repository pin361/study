import { ConCol } from "./con-col";

export class Logger {
    private readonly testName: string;

    constructor(testName: string) {
        this.testName = testName;
    }

    logResult(res: boolean): void {
        res ? this.logPassed() : this.logFailed();
    }

    logPassed(): void {
        ConCol.create().t(this.testName).g('PASSED').log();
    }

    logFailed(): void {
        ConCol.create().t(this.testName).g('FAILED').log();
    }
}
