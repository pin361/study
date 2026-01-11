"use strict";
var __awaiter = (this && this.__awaiter) || function (thisArg, _arguments, P, generator) {
    function adopt(value) { return value instanceof P ? value : new P(function (resolve) { resolve(value); }); }
    return new (P || (P = Promise))(function (resolve, reject) {
        function fulfilled(value) { try { step(generator.next(value)); } catch (e) { reject(e); } }
        function rejected(value) { try { step(generator["throw"](value)); } catch (e) { reject(e); } }
        function step(result) { result.done ? resolve(result.value) : adopt(result.value).then(fulfilled, rejected); }
        step((generator = generator.apply(thisArg, _arguments || [])).next());
    });
};
var __generator = (this && this.__generator) || function (thisArg, body) {
    var _ = { label: 0, sent: function() { if (t[0] & 1) throw t[1]; return t[1]; }, trys: [], ops: [] }, f, y, t, g = Object.create((typeof Iterator === "function" ? Iterator : Object).prototype);
    return g.next = verb(0), g["throw"] = verb(1), g["return"] = verb(2), typeof Symbol === "function" && (g[Symbol.iterator] = function() { return this; }), g;
    function verb(n) { return function (v) { return step([n, v]); }; }
    function step(op) {
        if (f) throw new TypeError("Generator is already executing.");
        while (g && (g = 0, op[0] && (_ = 0)), _) try {
            if (f = 1, y && (t = op[0] & 2 ? y["return"] : op[0] ? y["throw"] || ((t = y["return"]) && t.call(y), 0) : y.next) && !(t = t.call(y, op[1])).done) return t;
            if (y = 0, t) op = [op[0] & 2, t.value];
            switch (op[0]) {
                case 0: case 1: t = op; break;
                case 4: _.label++; return { value: op[1], done: false };
                case 5: _.label++; y = op[1]; op = [0]; continue;
                case 7: op = _.ops.pop(); _.trys.pop(); continue;
                default:
                    if (!(t = _.trys, t = t.length > 0 && t[t.length - 1]) && (op[0] === 6 || op[0] === 2)) { _ = 0; continue; }
                    if (op[0] === 3 && (!t || (op[1] > t[0] && op[1] < t[3]))) { _.label = op[1]; break; }
                    if (op[0] === 6 && _.label < t[1]) { _.label = t[1]; t = op; break; }
                    if (t && _.label < t[2]) { _.label = t[2]; _.ops.push(op); break; }
                    if (t[2]) _.ops.pop();
                    _.trys.pop(); continue;
            }
            op = body.call(thisArg, _);
        } catch (e) { op = [6, e]; y = 0; } finally { f = t = 0; }
        if (op[0] & 5) throw op[1]; return { value: op[0] ? op[1] : void 0, done: true };
    }
};
Object.defineProperty(exports, "__esModule", { value: true });
var fs = require("fs");
var FILE_NAMES = {
    source: './data/dadata-set.json',
    target: './addresses.txt',
};
function readJSONSync(filename) {
    try {
        var data = fs.readFileSync(filename, 'utf8');
        return JSON.parse(data);
    }
    catch (error) {
        console.error("\u041E\u0448\u0438\u0431\u043A\u0430 \u0447\u0442\u0435\u043D\u0438\u044F ".concat(filename, ":"), error);
        return null;
    }
}
function writeArrayAsLines(filename, stringArray) {
    return __awaiter(this, void 0, void 0, function () {
        var content;
        return __generator(this, function (_a) {
            try {
                content = stringArray.join('\n');
                fs.writeFileSync(filename, content);
                console.log('File recorded');
            }
            catch (error) {
                console.error('Error record file:', error);
            }
            return [2 /*return*/];
        });
    });
}
function writeField(field) {
    return field ? field : '';
}
function prepareAddress(dadataAddress) {
    var getHouse = function () {
        var house = dadataAddress.house ? "".concat(writeField(dadataAddress.house_type), " ").concat(writeField(dadataAddress.house)) : '';
        var block = dadataAddress.house && dadataAddress.block ? "".concat(writeField(dadataAddress.block_type), " ").concat(writeField(dadataAddress.block)) : '';
        return "".concat(house, ", ").concat(block);
    };
    var getFlat = function () {
        return dadataAddress.flat ? "".concat(writeField(dadataAddress.flat_type), " ").concat(writeField(dadataAddress.flat)) : '';
    };
    return "".concat(writeField(dadataAddress.region_with_type || dadataAddress.region), ",") +
        "".concat(writeField(dadataAddress.city_with_type || dadataAddress.area_with_type), ",") +
        "".concat(writeField(dadataAddress.city_district_with_type), ",") +
        "".concat(writeField(dadataAddress.street_with_type), ",") +
        "".concat(getHouse(), ",") +
        "".concat(getFlat());
}
function prepareAdresses() {
    var result = [];
    console.log('Reading Data...');
    var dadataAddresses = readJSONSync(FILE_NAMES.source);
    if (dadataAddresses === null || dadataAddresses === void 0 ? void 0 : dadataAddresses.length) {
        console.log('Preparing Data...');
        dadataAddresses.forEach(function (dadataAddress) {
            var address = '';
            if (dadataAddress) {
                var data = JSON.parse(dadataAddress)[0];
                address = prepareAddress(data);
            }
            result.push(address);
        });
        writeArrayAsLines(FILE_NAMES.target, result);
    }
}
prepareAdresses();
