import * as fs from 'fs';

const FILE_NAMES = {
    source: './data/dadata-set.json',
    target: './addresses.txt',
};

function readJSONSync(filename: string): any[] {
    try {
        const data = fs.readFileSync(filename, 'utf8');

        return JSON.parse(data);
    } catch (error) {
        console.error(`Ошибка чтения ${filename}:`, error);
        return null;
    }
}

async function writeArrayAsLines(filename: string, stringArray: string[]): Promise<void> {
    try {
        const content = stringArray.join('\n');
        fs.writeFileSync(filename, content);

        console.log('File recorded');
    } catch (error) {
        console.error('Error record file:', error);
    }
}

function writeField(field: unknown): string {
    return field ? <string>field : '';
}

function prepareAddress(dadataAddress: any): string {
    const getHouse = (): string => {
        const house = dadataAddress.house ? `${writeField(dadataAddress.house_type)} ${writeField(dadataAddress.house)}` : '';
        const block = dadataAddress.house && dadataAddress.block ? `${writeField(dadataAddress.block_type)} ${writeField(dadataAddress.block)}` : '';

        return `${house}, ${block}`;
    };

    const getFlat = (): string => {
        return dadataAddress.flat ? `${writeField(dadataAddress.flat_type)} ${writeField(dadataAddress.flat)}` : '';
    }

    return `${writeField(dadataAddress.region_with_type || dadataAddress.region)},`+
        `${writeField(dadataAddress.city_with_type || dadataAddress.area_with_type)},`+
        `${writeField(dadataAddress.city_district_with_type)},`+
        `${writeField(dadataAddress.street_with_type)},`+
        `${getHouse()},`+
        `${getFlat()}`;
}

function prepareAdresses(): void {
    const result: string[] = [];

    console.log('Reading Data...');

    const dadataAddresses = readJSONSync(FILE_NAMES.source);

    if(dadataAddresses?.length) {
        console.log('Preparing Data...');

        dadataAddresses.forEach((dadataAddress) => {
            let address = '';

            if(dadataAddress) {
                const data = JSON.parse(dadataAddress)[0];
                address = prepareAddress(data);
            }

           result.push(address);
        })

        writeArrayAsLines(FILE_NAMES.target, result);
    }
}

prepareAdresses();
