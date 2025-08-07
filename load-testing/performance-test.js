/**
 * @file: performance-test.js
 * @description: Нагрузочный тест для ProxyTracker API
 * @created: 2024-01-15
 */

import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate, Trend } from 'k6/metrics';

// Кастомные метрики
const errorRate = new Rate('error_rate');
const successRate = new Rate('success_rate');
const responseTime = new Trend('response_time', true);

// Конфигурация теста
export let options = {
  // Scenario 1: Smoke Test - базовая проверка
  scenarios: {
    smoke_test: {
      executor: 'constant-vus',
      vus: 1,
      duration: '30s',
      tags: { test_type: 'smoke' },
    },
    average_load: {
      executor: 'ramping-vus',
      startVUs: 5,
      stages: [
        { duration: '2m', target: 50 },   // Нарастание до 50 пользователей
        { duration: '5m', target: 50 },   // Удержание нагрузки 5 минут
        { duration: '2m', target: 100 },  // Повышение до 100 пользователей  
        { duration: '5m', target: 100 },  // Удержание пиковой нагрузки
        { duration: '2m', target: 0 },    // Снижение нагрузки
      ],
      tags: { test_type: 'average_load' },
    },
    stress_test: {
      executor: 'ramping-vus',
      startVUs: 100,
      stages: [
        { duration: '1m', target: 200 },  // Быстрое нарастание
        { duration: '3m', target: 200 },  // Стресс-тест
        { duration: '1m', target: 0 },    // Быстрое снижение
      ],
      tags: { test_type: 'stress' },
    },
  },
  
  // Пороги для прохождения теста
  thresholds: {
    http_req_duration: ['p(95)<2000'], // 95% запросов должны быть быстрее 2s
    http_req_failed: ['rate<0.05'],    // Менее 5% неудачных запросов
    error_rate: ['rate<0.05'],         // Кастомная метрика ошибок
    success_rate: ['rate>0.95'],       // Более 95% успешных запросов
  },
  
  // Теги для фильтрации результатов
  tags: {
    application: 'proxytracker',
    environment: 'test',
  },
};

// Базовый URL и конфигурация
const BASE_URL = 'http://localhost:8083';
const API_ENDPOINT = `${BASE_URL}/api/v1/proxy`;
const HEALTH_ENDPOINT = `${BASE_URL}/api/v1/health`;

// Тестовые данные
const TEST_PAYLOADS = [
  { 
    type: 'simple', 
    data: { test: 'basic', timestamp: new Date().toISOString() } 
  },
  { 
    type: 'medium', 
    data: { 
      user: 'test_user', 
      action: 'performance_test',
      payload: Array(100).fill(0).map((_, i) => ({ id: i, value: `data_${i}` })),
      timestamp: new Date().toISOString()
    }
  },
  { 
    type: 'large', 
    data: { 
      bulk_data: Array(1000).fill(0).map((_, i) => ({
        record_id: i,
        user_data: `user_${i}`,
        metadata: { created: new Date().toISOString(), version: '1.0' }
      })),
      test_type: 'load_test',
      timestamp: new Date().toISOString()
    }
  }
];

// Главная функция теста
export default function() {
  // Выбираем случайную тестовую нагрузку
  const payload = TEST_PAYLOADS[Math.floor(Math.random() * TEST_PAYLOADS.length)];
  
  // Конфигурация HTTP запроса
  const params = {
    headers: {
      'Content-Type': 'application/json',
      'User-Agent': 'k6-load-test/1.0',
    },
    timeout: '30s',
    tags: {
      payload_type: payload.type,
    },
  };

  // Выполняем POST запрос к proxy endpoint
  const startTime = Date.now();
  const response = http.post(API_ENDPOINT, JSON.stringify(payload.data), params);
  const endTime = Date.now();
  
  // Записываем кастомные метрики
  const duration = endTime - startTime;
  responseTime.add(duration);

  // Проверки ответа
  const isSuccess = check(response, {
    'status is 200 or 5xx': (r) => r.status === 200 || r.status >= 500,
    'response time < 10s': (r) => r.timings.duration < 10000,
    'response has content': (r) => r.body && r.body.length > 0,
    'no timeout error': (r) => !r.error_code || r.error_code !== 1050,
  });

  // Дополнительные проверки для успешных ответов
  if (response.status === 200) {
    check(response, {
      'response is JSON': (r) => {
        try {
          JSON.parse(r.body);
          return true;
        } catch (e) {
          return false;
        }
      },
      'response has session_id': (r) => {
        try {
          const data = JSON.parse(r.body);
          return data.session_id !== undefined;
        } catch (e) {
          return false;
        }
      },
    });
    successRate.add(1);
    errorRate.add(0);
  } else {
    console.log(`Request failed: ${response.status} - ${response.body}`);
    successRate.add(0);
    errorRate.add(1);
  }

  // Случайная пауза между запросами (реалистичная нагрузка)
  sleep(Math.random() * 3 + 1); // 1-4 секунды
}

// Функция setup - выполняется один раз перед тестом
export function setup() {
  // Проверяем доступность health endpoint
  const healthResponse = http.get(HEALTH_ENDPOINT);
  if (healthResponse.status !== 200) {
    console.log('Warning: Health check failed, but continuing with test');
  }
  
  console.log('=== Performance Test Configuration ===');
  console.log(`Target: ${BASE_URL}`);
  console.log(`Test Scenarios: ${Object.keys(options.scenarios).join(', ')}`);
  console.log(`Payload Types: ${TEST_PAYLOADS.map(p => p.type).join(', ')}`);
  console.log('=====================================');
  
  return {
    apiUrl: API_ENDPOINT,
    testStart: new Date().toISOString(),
  };
}

// Функция teardown - выполняется один раз после теста
export function teardown(data) {
  console.log('=== Performance Test Results ===');
  console.log(`Test started: ${data.testStart}`);
  console.log(`Test ended: ${new Date().toISOString()}`);
  console.log('Check logs and metrics for detailed results');
  console.log('===============================');
}