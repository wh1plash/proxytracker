/**
 * @file: smoke-test.js
 * @description: Простой smoke test для проверки базовой функциональности ProxyTracker
 * @created: 2024-01-15
 */

import http from 'k6/http';
import { check, sleep } from 'k6';

// Простая конфигурация для smoke test
export let options = {
  vus: 1, // 1 виртуальный пользователь
  duration: '30s', // 30 секунд
  
  thresholds: {
    http_req_duration: ['p(95)<5000'], // 95% запросов должны быть быстрее 5s
    http_req_failed: ['rate<0.1'],     // Менее 10% неудачных запросов
  },
};

// Конфигурация  
const BASE_URL = 'http://localhost:8083';

export default function() {
  // 1. Проверяем health endpoint
  let healthResponse = http.get(`${BASE_URL}/api/v1/health`);
  check(healthResponse, {
    'health check status is 200': (r) => r.status === 200,
  });

  // 2. Проверяем stats endpoint  
  let statsResponse = http.get(`${BASE_URL}/api/v1/stats`);
  check(statsResponse, {
    'stats check status is 200': (r) => r.status === 200,
  });

  // 3. Проверяем metrics endpoint
  let metricsResponse = http.get(`${BASE_URL}/metrics`);
  check(metricsResponse, {
    'metrics check status is 200': (r) => r.status === 200,
    'metrics contains proxytracker': (r) => r.body.includes('proxytracker'),
  });

  // 4. Тестируем основной proxy endpoint
  const testPayload = {
    test: 'smoke_test',
    timestamp: new Date().toISOString(),
  };

  const params = {
    headers: {
      'Content-Type': 'application/json',
    },
  };

  let proxyResponse = http.post(`${BASE_URL}/api/v1/proxy`, JSON.stringify(testPayload), params);
  
  // Ожидаем либо успех (200), либо ошибку подключения к внешнему API (500)
  check(proxyResponse, {
    'proxy response is valid': (r) => r.status === 200 || r.status === 500,
    'proxy response time < 10s': (r) => r.timings.duration < 10000,
  });

  sleep(1);
}

export function setup() {
  console.log('🔥 Starting ProxyTracker Smoke Test');
  console.log(`Target: ${BASE_URL}`);
}

export function teardown() {
  console.log('✅ Smoke Test Completed');
}