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
var data_set_1 = require("./data-set");
var promises_1 = require("fs/promises");
var DaDataSetFilePath = './data/dadata-set.json';
var DaDataOption = {
    url: 'https://cleaner.dadata.ru/api/v1/clean/address',
    token: 'e6777d10ecb893477066c96f26df9f69b8e7d3a8',
    secret: '1993417af41831e91b1862677b12a0d854918972',
    frequency: 1000 / 20,
};
var NormalAddreses = [];
var addresses = data_set_1.TEST_ADDRESS_DATA_SET;
function normalizeAddress(address) {
    return __awaiter(this, void 0, void 0, function () {
        var options;
        return __generator(this, function (_a) {
            if (!(address === null || address === void 0 ? void 0 : address.trim().length)) {
                return [2 /*return*/, Promise.resolve('')];
            }
            options = {
                method: "POST",
                mode: "cors",
                headers: {
                    "Content-Type": "application/json",
                    "Authorization": "Token " + DaDataOption.token,
                    "X-Secret": DaDataOption.secret
                },
                body: JSON.stringify([address]),
            };
            return [2 /*return*/, fetch(DaDataOption.url, options)
                    .then(function (response) { return response.text(); })
                    .catch(function (error) { return console.log("error", error); })];
        });
    });
}
function save2file() {
    (0, promises_1.writeFile)(DaDataSetFilePath, JSON.stringify(NormalAddreses));
}
function logProgress(length, index) {
    var percent = ((index / length) * 100).toFixed(2);
    process.stdout.write("\rProgress: ".concat(percent, "%"));
}
function normalizeAddresses() {
    return __awaiter(this, arguments, void 0, function (index) {
        if (index === void 0) { index = 0; }
        return __generator(this, function (_a) {
            logProgress(addresses.length, index);
            setTimeout(function () {
                if (index < addresses.length) {
                    normalizeAddress(addresses[index])
                        .then(function (result) {
                        NormalAddreses.push(result);
                        normalizeAddresses(index + 1);
                    });
                }
                else {
                    save2file();
                }
            }, DaDataOption.frequency);
            return [2 /*return*/];
        });
    });
}
normalizeAddresses();
