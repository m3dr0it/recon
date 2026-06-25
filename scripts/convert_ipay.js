const XLSX = require('xlsx');
const fs = require('fs');
const path = require('path');

const inputPath = path.join('data', 'ipay', 'Payment_20260506_015934.xlsx');
const outputPath = path.join('data', 'ipay', 'ipay_payments.csv');

const wb = XLSX.readFile(inputPath);
const ws = wb.Sheets[wb.SheetNames[0]];
const data = XLSX.utils.sheet_to_json(ws, { header: 1, raw: false, dateNF: 'yyyy-mm-dd hh:mm:ss' });

// Skip header (row 0) and last row (Grand Total)
const rows = data.slice(1, -1);

const header = 'date,trans_id,merchant_ref_no,merchant_code,merchant_name,payment_method,payment_category,card_type,user_name,prod_desc,remark,terminal_id,original_currency,forex_rate,original_amount,amount,discount,finance,gst,commission,total,status,payment_notice';

function escapeCsv(val) {
    let s = val === null || val === undefined ? '' : String(val);
    if (s.includes(',') || s.includes('"') || s.includes('\n')) {
        s = '"' + s.replace(/"/g, '""') + '"';
    }
    return s;
}

const csvRows = rows.map(r => {
    return [
        r[1],   // Date
        r[2],   // TransId
        r[3],   // Merchant RefNo
        r[4],   // MerchantCode
        r[5],   // Merchant Name
        r[6],   // Payment Method
        r[7],   // Payment Category
        r[8],   // Card type
        r[9],   // User Name
        r[10],  // ProdDesc
        r[11],  // Remark
        r[12],  // TerminalID
        r[13],  // Original Currency
        r[14],  // Forex Rate
        r[15] || '0',  // Original Amount
        r[16] || '0',  // Amount
        r[17] || '0',  // Discount
        r[18] || '0',  // Finance
        r[19] || '0',  // GST
        r[20] || '0',  // Comm
        r[21] || '0',  // Total
        r[22],  // Status
        r[23],  // Payment Notice
    ].map(escapeCsv).join(',');
});

fs.writeFileSync(outputPath, header + '\n' + csvRows.join('\n') + '\n');
console.log('CSV written:', rows.length, 'data rows to', outputPath);
