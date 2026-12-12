const SHEETS = {
  SETTINGS: 'Настройки',
  TRANSACTIONS: 'Транзакции',
  BUDGETS: 'Бюджеты',
  REPORT: 'Отчёт'
};

const TOKEN_KEY = 'FINTRACK_TOKEN';
const AUTO_SEND_HANDLER = 'autoSend';

// ==================== МЕНЮ ====================

function onOpen() {
  SpreadsheetApp.getUi()
    .createMenu('FinTrack')
    .addItem('Подготовить листы', 'prepareSheets')
    .addItem('Настроить подключение', 'setupConnection')
    .addItem('Проверить подключение', 'checkConnection')
    .addSeparator()
    .addItem('Регистрация', 'register')
    .addItem('Войти', 'login')
    .addItem('Выйти', 'logout')
    .addSeparator()
    .addItem('Отправить бюджеты', 'sendBudgets')
    .addItem('Отправить транзакции', 'sendTransactions')
    .addItem('Получить отчёт', 'loadReport')
    .addSeparator()
    .addItem('Включить автоотправку', 'enableAutoSend')
    .addItem('Выключить автоотправку', 'disableAutoSend')
    .addToUi();
}

// ==================== ЛИСТЫ ====================

function getSheet(name) {
  const book = SpreadsheetApp.getActiveSpreadsheet();

  return book.getSheetByName(name)
    || book.insertSheet(name);
}

function prepareSheets() {
  prepareSettings();
  prepareTransactions();
  prepareBudgets();
  prepareReport();

  SpreadsheetApp.getUi().alert(
    'Листы FinTrack подготовлены'
  );
}

function prepareSettings() {
  const sheet = getSheet(SHEETS.SETTINGS);

  sheet.getRange('A1:A3').setValues([
    ['API URL'],
    ['Логин'],
    ['Авторизация']
  ]);

  if (!sheet.getRange('B3').getValue()) {
    sheet.getRange('B3').setValue('Не выполнена');
  }

  sheet.getRange('A1:A3')
    .setFontWeight('bold')
    .setBackground('#e8f0fe');

  sheet.setColumnWidth(1, 180);
  sheet.setColumnWidth(2, 450);
}

function prepareTransactions() {
  const sheet = getSheet(SHEETS.TRANSACTIONS);

  setHeader(sheet, [
    'Дата',
    'Категория',
    'Сумма',
    'Описание',
    'Статус'
  ]);

  sheet.getRange('A2:A').setNumberFormat('yyyy-mm-dd');
  sheet.getRange('C2:C').setNumberFormat('#,##0.00');

  sheet.setColumnWidth(1, 130);
  sheet.setColumnWidth(2, 180);
  sheet.setColumnWidth(3, 120);
  sheet.setColumnWidth(4, 250);
  sheet.setColumnWidth(5, 350);
}

function prepareBudgets() {
  const sheet = getSheet(SHEETS.BUDGETS);

  setHeader(sheet, [
    'Категория',
    'Лимит',
    'Статус'
  ]);

  sheet.getRange('B2:B').setNumberFormat('#,##0.00');

  sheet.setColumnWidth(1, 200);
  sheet.setColumnWidth(2, 150);
  sheet.setColumnWidth(3, 350);
}

function prepareReport() {
  const sheet = getSheet(SHEETS.REPORT);

  const now = new Date();

  const firstDay = new Date(
    now.getFullYear(),
    now.getMonth(),
    1
  );

  const lastDay = new Date(
    now.getFullYear(),
    now.getMonth() + 1,
    0
  );

  sheet.getRange('A1:A3').setValues([
    ['Дата начала'],
    ['Дата окончания'],
    ['Общие расходы']
  ]);

  if (!sheet.getRange('B1').getValue()) {
    sheet.getRange('B1').setValue(firstDay);
  }

  if (!sheet.getRange('B2').getValue()) {
    sheet.getRange('B2').setValue(lastDay);
  }

  sheet.getRange('B1:B2')
    .setNumberFormat('yyyy-mm-dd');

  sheet.getRange('B3')
    .setNumberFormat('#,##0.00');

  sheet.getRange('A1:A3').setFontWeight('bold');

  sheet.getRange('A5:E5').setValues([[
    'Категория',
    'Расходы',
    'Бюджет',
    'Остаток',
    'Использовано'
  ]]);

  styleHeader(sheet.getRange('A5:E5'));

  sheet.setColumnWidth(1, 200);
  sheet.setColumnWidths(2, 4, 150);
  sheet.setFrozenRows(5);
}

function setHeader(sheet, headers) {
  const range = sheet.getRange(
    1, 1, 1, headers.length
  );

  range.setValues([headers]);
  styleHeader(range);

  sheet.setFrozenRows(1);
}

function styleHeader(range) {
  range
    .setBackground('#1a73e8')
    .setFontColor('#ffffff')
    .setFontWeight('bold')
    .setVerticalAlignment('middle');
}

// ==================== НАСТРОЙКИ ====================

function setupConnection() {
  const ui = SpreadsheetApp.getUi();
  const sheet = getSheet(SHEETS.SETTINGS);

  const result = ui.prompt(
    'Подключение к FinTrack',
    'Введите публичный HTTPS-адрес API:',
    ui.ButtonSet.OK_CANCEL
  );

  if (result.getSelectedButton() !== ui.Button.OK) {
    return;
  }

  const url = result.getResponseText()
    .trim()
    .replace(/\/+$/, '');

  if (!/^https:\/\/[a-z0-9.-]+(:\d+)?$/i.test(url)) {
    ui.alert('Необходимо указать HTTPS-адрес без пути');
    return;
  }

  const previousUrl = String(
    sheet.getRange('B1').getValue()
  ).trim();

  if (previousUrl !== url) {
    clearToken();
  }

  sheet.getRange('B1').setValue(url);

  checkConnection();
}

function getApiUrl() {
  const sheet = getSheet(SHEETS.SETTINGS);

  const url = String(sheet.getRange('B1').getValue())
    .trim()
    .replace(/\/+$/, '');

  if (!/^https:\/\/[a-z0-9.-]+(:\d+)?$/i.test(url)) {
    throw new Error(
      'Укажите публичный HTTPS-адрес API'
    );
  }

  return url;
}

function checkConnection() {
  const ui = SpreadsheetApp.getUi();

  try {
    const ping = apiRequest('get', '/ping', null, false);
    const ready = apiRequest('get', '/ready', null, false);

    ui.alert(
      'Проверка подключения',
      '/ping: HTTP ' + ping.code +
      '\n/ready: HTTP ' + ready.code +
      '\n\n' +
      (ping.ok && ready.ok
        ? 'FinTrack доступен'
        : 'Ошибка подключения'),
      ui.ButtonSet.OK
    );
  } catch (error) {
    ui.alert(error.message);
  }
}

// ==================== АВТОРИЗАЦИЯ ====================

function register() {
  authenticate('/api/auth/register');
}

function login() {
  authenticate('/api/auth/login');
}

function authenticate(path) {
  const ui = SpreadsheetApp.getUi();

  const loginResult = ui.prompt(
    'FinTrack',
    'Введите логин:',
    ui.ButtonSet.OK_CANCEL
  );

  if (loginResult.getSelectedButton() !== ui.Button.OK) {
    return;
  }

  const passwordResult = ui.prompt(
    'FinTrack',
    'Введите пароль:',
    ui.ButtonSet.OK_CANCEL
  );

  if (passwordResult.getSelectedButton() !== ui.Button.OK) {
    return;
  }

  const username = loginResult.getResponseText().trim();
  const password = passwordResult.getResponseText();

  if (!username || !password) {
    ui.alert('Логин и пароль обязательны');
    return;
  }

  try {
    const response = apiRequest(
      'post',
      path,
      {
        login: username,
        password: password
      },
      false
    );

    if (!response.ok) {
      ui.alert(response.error);
      return;
    }

    const token = response.data && response.data.token;

    if (!token) {
      ui.alert('API не вернул JWT-токен');
      return;
    }

    PropertiesService
      .getUserProperties()
      .setProperty(TOKEN_KEY, token);

    const sheet = getSheet(SHEETS.SETTINGS);

    sheet.getRange('B2').setValue(username);

    sheet.getRange('B3')
      .setValue('Выполнена')
      .setFontColor('#188038');

    ui.alert('Авторизация выполнена');
  } catch (error) {
    ui.alert(error.message);
  }
}

function getToken() {
  return PropertiesService
    .getUserProperties()
    .getProperty(TOKEN_KEY);
}

function clearToken() {
  PropertiesService
    .getUserProperties()
    .deleteProperty(TOKEN_KEY);

  getSheet(SHEETS.SETTINGS)
    .getRange('B3')
    .setValue('Не выполнена')
    .setFontColor('#d93025');
}

function logout() {
  clearToken();
  removeAutoSendTriggers();

  getSheet(SHEETS.SETTINGS)
    .getRange('B2')
    .clearContent();

  SpreadsheetApp.getUi().alert(
    'Вы вышли из FinTrack'
  );
}

// ==================== HTTP API ====================

function apiRequest(method, path, body, auth = true) {
  const headers = {
    'X-Pinggy-No-Screen': 'true'
  };

  if (auth) {
    const token = getToken();

    if (!token) {
      throw new Error(
        'Сначала выполните вход в FinTrack'
      );
    }

    headers.Authorization = 'Bearer ' + token;
  }

  const options = {
    method: method,
    headers: headers,
    muteHttpExceptions: true,
    followRedirects: false
  };

  if (body !== null && body !== undefined) {
    options.contentType = 'application/json';
    options.payload = JSON.stringify(body);
  }

  const response = UrlFetchApp.fetch(
    getApiUrl() + path,
    options
  );

  const code = response.getResponseCode();
  const text = response.getContentText();

  let data = null;

  try {
    data = JSON.parse(text);
  } catch (_) {
    data = text;
  }

  if (auth && code === 401) {
    clearToken();

    throw new Error(
      'Сессия истекла. Выполните вход повторно'
    );
  }

  const ok = code >= 200 && code < 300;

  let error = '';

  if (!ok) {
    error = data && data.error
      ? String(data.error)
      : 'Проверьте доступность API';

    error = 'HTTP ' + code + ': ' + error;
  }

  return {
    ok: ok,
    code: code,
    data: data,
    error: error
  };
}

// ==================== ТРАНЗАКЦИИ ====================

function sendTransactions() {
  sendRows(
    SHEETS.TRANSACTIONS,
    5,
    sendTransactionRow
  );
}

function sendTransactionRow(sheet, row) {
  const values = sheet.getRange(
    row, 1, 1, 5
  ).getValues()[0];

  const [date, category, amount, description, status] =
    values;

  if (isSent(status)) {
    return false;
  }

  if (isEmpty(date) && isEmpty(category) && isEmpty(amount)) {
    return false;
  }

  try {
    const payload = {
      date: formatDate(date),
      category: validateCategory(category),
      amount: validateAmount(amount),
      description: String(description || '').trim()
    };

    const response = apiRequest(
      'post',
      '/api/transactions',
      payload
    );

    if (response.ok) {
      const id = response.data && response.data.id;

      setStatus(
        sheet,
        row,
        5,
        id ? 'OK / ' + id : 'OK',
        true
      );

      return true;
    }

    setStatus(sheet, row, 5, response.error, false);

    return false;
  } catch (error) {
    setStatus(sheet, row, 5, error.message, false);

    return false;
  }
}

// ==================== БЮДЖЕТЫ ====================

function sendBudgets() {
  sendRows(
    SHEETS.BUDGETS,
    3,
    sendBudgetRow
  );
}

function sendBudgetRow(sheet, row) {
  const values = sheet.getRange(
    row, 1, 1, 3
  ).getValues()[0];

  const [category, limit, status] = values;

  if (isSent(status)) {
    return false;
  }

  if (isEmpty(category) && isEmpty(limit)) {
    return false;
  }

  try {
    const payload = {
      category: validateCategory(category),
      limit: validateAmount(limit)
    };

    const response = apiRequest(
      'post',
      '/api/budgets',
      payload
    );

    if (response.ok) {
      setStatus(sheet, row, 3, 'OK', true);

      return true;
    }

    setStatus(sheet, row, 3, response.error, false);

    return false;
  } catch (error) {
    setStatus(sheet, row, 3, error.message, false);

    return false;
  }
}

// ==================== ОТПРАВКА СТРОК ====================

function sendRows(sheetName, statusColumn, handler) {
  const ui = SpreadsheetApp.getUi();

  if (!getToken()) {
    ui.alert('Сначала выполните вход');
    return;
  }

  const sheet = getSheet(sheetName);
  const lastRow = sheet.getLastRow();

  if (lastRow < 2) {
    ui.alert('Нет данных для отправки');
    return;
  }

  const lock = LockService.getDocumentLock();

  if (!lock.tryLock(10000)) {
    ui.alert('Отправка уже выполняется');
    return;
  }

  let sent = 0;

  try {
    for (let row = 2; row <= lastRow; row++) {
      if (!getToken()) {
        break;
      }

      if (handler(sheet, row)) {
        sent++;
      }
    }
  } finally {
    lock.releaseLock();
  }

  ui.alert(
    'Отправлено строк: ' + sent +
    '\nРезультаты смотрите в колонке «Статус»'
  );
}

function setStatus(sheet, row, column, message, success) {
  sheet.getRange(row, column)
    .setValue(message)
    .setFontColor(success ? '#188038' : '#d93025');
}

function isSent(status) {
  return /^OK(?:\s*\/.*)?$/.test(
    String(status || '').trim()
  );
}

// ==================== ОТЧЁТ ====================

function loadReport() {
  const ui = SpreadsheetApp.getUi();
  const sheet = getSheet(SHEETS.REPORT);

  try {
    const from = formatDate(
      sheet.getRange('B1').getValue()
    );

    const to = formatDate(
      sheet.getRange('B2').getValue()
    );

    if (from > to) {
      throw new Error(
        'Дата начала должна быть раньше даты окончания'
      );
    }

    const path = '/api/reports/details'
      + '?from=' + encodeURIComponent(from)
      + '&to=' + encodeURIComponent(to);

    const response = apiRequest('get', path);

    if (!response.ok) {
      ui.alert(response.error);
      return;
    }

    const report = response.data;
    const categories = report.categories || [];

    const lastRow = sheet.getLastRow();

    if (lastRow >= 6) {
      sheet.getRange(6, 1, lastRow - 5, 5)
        .clearContent()
        .clearFormat();
    }

    sheet.getRange('B3').setValue(report.total || 0);

    const rows = categories.map(item => [
      safeText(item.category),
      Number(item.spent || 0),
      item.budget == null ? '' : Number(item.budget),
      item.remaining == null ? '' : Number(item.remaining),
      item.usage_percent == null
        ? ''
        : Number(item.usage_percent) / 100
    ]);

    if (rows.length > 0) {
      const requiredRows = rows.length + 5;

      if (requiredRows > sheet.getMaxRows()) {
        sheet.insertRowsAfter(
          sheet.getMaxRows(),
          requiredRows - sheet.getMaxRows()
        );
      }

      sheet.getRange(6, 1, rows.length, 5)
        .setValues(rows);

      sheet.getRange(6, 2, rows.length, 3)
        .setNumberFormat('#,##0.00');

      sheet.getRange(6, 5, rows.length, 1)
        .setNumberFormat('0.00%');
    }

    createReportChart(sheet, rows.length);

    SpreadsheetApp.getActiveSpreadsheet()
      .setActiveSheet(sheet);

    ui.alert('Отчёт обновлён');
  } catch (error) {
    ui.alert(error.message);
  }
}

function createReportChart(sheet, count) {
  sheet.getCharts().forEach(chart => {
    sheet.removeChart(chart);
  });

  if (count === 0) {
    return;
  }

  const chart = sheet.newChart()
    .setChartType(Charts.ChartType.PIE)
    .addRange(sheet.getRange(5, 1, count + 1, 2))
    .setPosition(5, 7, 0, 0)
    .setOption('title', 'Расходы по категориям')
    .setOption('pieHole', 0.4)
    .setOption('width', 500)
    .setOption('height', 350)
    .build();

  sheet.insertChart(chart);
}

// ==================== АВТООТПРАВКА ====================

function enableAutoSend() {
  const ui = SpreadsheetApp.getUi();

  if (!getToken()) {
    ui.alert('Сначала выполните вход');
    return;
  }

  const exists = ScriptApp.getProjectTriggers()
    .some(trigger =>
      trigger.getHandlerFunction() === AUTO_SEND_HANDLER
    );

  if (!exists) {
    ScriptApp.newTrigger(AUTO_SEND_HANDLER)
      .forSpreadsheet(
        SpreadsheetApp.getActiveSpreadsheet()
      )
      .onEdit()
      .create();
  }

  ui.alert('Автоматическая отправка включена');
}

function disableAutoSend() {
  removeAutoSendTriggers();

  SpreadsheetApp.getUi().alert(
    'Автоматическая отправка выключена'
  );
}

function removeAutoSendTriggers() {
  ScriptApp.getProjectTriggers()
    .filter(trigger =>
      trigger.getHandlerFunction() === AUTO_SEND_HANDLER
    )
    .forEach(trigger =>
      ScriptApp.deleteTrigger(trigger)
    );
}

function autoSend(event) {
  if (!event || !event.range || !getToken()) {
    return;
  }

  const sheet = event.range.getSheet();
  const name = sheet.getName();

  if (
    name !== SHEETS.TRANSACTIONS &&
    name !== SHEETS.BUDGETS
  ) {
    return;
  }

  const requiredColumns =
    name === SHEETS.TRANSACTIONS ? 4 : 2;

  if (event.range.getColumn() > requiredColumns) {
    return;
  }

  const lock = LockService.getDocumentLock();

  if (!lock.tryLock(10000)) {
    return;
  }

  try {
    const firstRow = Math.max(2, event.range.getRow());
    const lastRow = event.range.getLastRow();

    for (let row = firstRow; row <= lastRow; row++) {
      if (!getToken()) {
        break;
      }

      if (name === SHEETS.TRANSACTIONS) {
        const [date, category, amount, description] =
          sheet.getRange(row, 1, 1, 4).getValues()[0];

        if (
          !isEmpty(date) &&
          !isEmpty(category) &&
          !isEmpty(amount) &&
          !isEmpty(description)
        ) {
          sendTransactionRow(sheet, row);
        }
      }

      if (name === SHEETS.BUDGETS) {
        const [category, limit] =
          sheet.getRange(row, 1, 1, 2).getValues()[0];

        if (!isEmpty(category) && !isEmpty(limit)) {
          sendBudgetRow(sheet, row);
        }
      }
    }
  } finally {
    lock.releaseLock();
  }
}

// ==================== ВАЛИДАЦИЯ ====================

function isEmpty(value) {
  return value === null ||
    value === undefined ||
    String(value).trim() === '';
}

function validateCategory(value) {
  const category = String(value || '').trim();

  if (!category) {
    throw new Error('Укажите категорию');
  }

  return category;
}

function validateAmount(value) {
  if (isEmpty(value)) {
    throw new Error('Укажите сумму');
  }

  const amount = typeof value === 'number'
    ? value
    : Number(
        String(value)
          .replace(/\s/g, '')
          .replace(',', '.')
      );

  if (!Number.isFinite(amount) || amount <= 0) {
    throw new Error(
      'Сумма должна быть положительным числом'
    );
  }

  return amount;
}

function formatDate(value) {
  if (value instanceof Date && !isNaN(value.getTime())) {
    return Utilities.formatDate(
      value,
      SpreadsheetApp
        .getActiveSpreadsheet()
        .getSpreadsheetTimeZone(),
      'yyyy-MM-dd'
    );
  }

  const text = String(value || '').trim();

  if (/^\d{4}-\d{2}-\d{2}$/.test(text)) {
    return text;
  }

  const match = text.match(
    /^(\d{2})\.(\d{2})\.(\d{4})$/
  );

  if (match) {
    return match[3] + '-' + match[2] + '-' + match[1];
  }

  throw new Error('Укажите корректную дату');
}

function safeText(value) {
  const text = String(value || '');

  return /^[=+\-@]/.test(text)
    ? "'" + text
    : text;
}