export class ConCol {
    private static instance: ConCol;
    private buffer: unknown[] = [];

    static create(): ConCol {
        if(!ConCol.instance) {
            ConCol.instance = new ConCol();
        }

        return ConCol.instance;
    }

    t(value: unknown): ConCol {
        this.buffer.push(value);

        return this;
    }

    r(value: unknown): ConCol {
        this.buffer.push(`\x1b[31m${value}\x1b[0m`);

        return this;
    }

    g(value: unknown): ConCol {
        this.buffer.push(`\x1b[32m${value}\x1b[0m`);

        return this;
    }

    b(value: unknown): ConCol {
        this.buffer.push(`\x1b[36m${value}\x1b[0m`);

        return this;
    }

    log(reset = true): void {
        console.log(...this.buffer);

        if(reset) {
            this.buffer = [];
        }
    }
}
