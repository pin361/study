import { Equalitor } from './core/equalitor';

export interface ITester<T> {
    expect(target: T): Equalitor<T>
}
