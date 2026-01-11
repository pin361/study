import { ADDRESS_DATA_SET, TEST_ADDRESS_DATA_SET } from "./data-set";
import { writeFile } from 'fs/promises';

type TDaDataInfo = unknown;
const DaDataSetFilePath = './data/dadata-set.json';
const DaDataOption = {
    url: 'https://cleaner.dadata.ru/api/v1/clean/address',
    token: 'e6777d10ecb893477066c96f26df9f69b8e7d3a8',
    secret: '1993417af41831e91b1862677b12a0d854918972',
    frequency: 1000 / 20,

};
const NormalAddreses: TDaDataInfo[] = [];

const addresses = TEST_ADDRESS_DATA_SET;

async function normalizeAddress(address: string): Promise<TDaDataInfo | string> {
    if(!address?.trim().length) {
        return Promise.resolve('');
    } 

    const options: RequestInit = {
        method: "POST",
        mode: "cors",
        headers: {
            "Content-Type": "application/json",
            "Authorization": "Token " + DaDataOption.token,
            "X-Secret": DaDataOption.secret
        },
        body: JSON.stringify([address]),
    };

    return fetch(DaDataOption.url, options)
        .then(response => response.text())
        .catch(error => console.log("error", error));
}

function save2file(): void {
    writeFile(DaDataSetFilePath, JSON.stringify(NormalAddreses));
}

function logProgress(length: number, index: number): void {
    const percent = ((index / length) * 100).toFixed(2);

    process.stdout.write(`\rProgress: ${percent}%`);
}

async function normalizeAddresses(index = 0): Promise<void> {
    logProgress(addresses.length, index);

    setTimeout(() => {
        if(index < addresses.length) {
            normalizeAddress(addresses[index])
                .then((result) => {
                    NormalAddreses.push(result);

                    normalizeAddresses(index + 1);
                });
        } else {
            save2file();
        }
    }, DaDataOption.frequency);
}

normalizeAddresses();
