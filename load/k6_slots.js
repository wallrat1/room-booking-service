import http from 'k6/http';
import { check, sleep } from 'k6';

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';

function nextDateString(daysAhead = 1) {
  const d = new Date();
  d.setUTCDate(d.getUTCDate() + daysAhead);
  const y = d.getUTCFullYear();
  const m = String(d.getUTCMonth() + 1).padStart(2, '0');
  const day = String(d.getUTCDate()).padStart(2, '0');
  return `${y}-${m}-${day}`;
}

export const options = {
  scenarios: {
    slots_read_hot_path: {
      executor: 'constant-arrival-rate',
      rate: 50,
      timeUnit: '1s',
      duration: '2m',
      preAllocatedVUs: 20,
      maxVUs: 100,
    },
    slots_read_ramp: {
      executor: 'ramping-arrival-rate',
      startRate: 10,
      timeUnit: '1s',
      preAllocatedVUs: 20,
      maxVUs: 150,
      stages: [
        { target: 25, duration: '30s' },
        { target: 50, duration: '1m' },
        { target: 100, duration: '30s' },
        { target: 0, duration: '10s' },
      ],
      exec: 'rampScenario',
    },
  },
  thresholds: {
    http_req_failed: ['rate<0.001'],
    http_req_duration: ['p(95)<200', 'p(99)<500'],
    checks: ['rate>0.99'],
  },
};

export function setup() {
  const adminLoginResp = http.post(
    `${BASE_URL}/dummyLogin`,
    JSON.stringify({ role: 'admin' }),
    { headers: { 'Content-Type': 'application/json' } }
  );

  check(adminLoginResp, {
    'dummyLogin admin status 200': (r) => r.status === 200,
  });

  const adminToken = adminLoginResp.json('token');
  const authHeaders = {
    Authorization: `Bearer ${adminToken}`,
    'Content-Type': 'application/json',
  };

  const roomResp = http.post(
    `${BASE_URL}/rooms/create`,
    JSON.stringify({
      name: `load-room-${Date.now()}`,
      description: 'room for k6 load test',
      capacity: 6,
    }),
    { headers: authHeaders }
  );

  check(roomResp, {
    'create room status 201': (r) => r.status === 201,
  });

  const roomId = roomResp.json('room.id');

  const date = nextDateString(1);

  const scheduleResp = http.post(
    `${BASE_URL}/rooms/${roomId}/schedule/create`,
    JSON.stringify({
      roomId,
      daysOfWeek: [1, 2, 3, 4, 5, 6, 7],
      startTime: '09:00',
      endTime: '18:00',
    }),
    { headers: authHeaders }
  );

  check(scheduleResp, {
    'create schedule status 201': (r) => r.status === 201,
  });

  return {
    roomId,
    date,
    adminToken,
  };
}

export default function (data) {
  const res = http.get(
    `${BASE_URL}/rooms/${data.roomId}/slots/list?date=${data.date}`,
    {
      headers: {
        Authorization: `Bearer ${data.adminToken}`,
      },
    }
  );

  check(res, {
    'slots/list status 200': (r) => r.status === 200,
    'slots key exists': (r) => {
      const body = r.json();
      return body && Array.isArray(body.slots);
    },
  });

  sleep(0.1);
}

export function rampScenario(data) {
  const res = http.get(
    `${BASE_URL}/rooms/${data.roomId}/slots/list?date=${data.date}`,
    {
      headers: {
        Authorization: `Bearer ${data.adminToken}`,
      },
    }
  );

  check(res, {
    'ramp slots/list status 200': (r) => r.status === 200,
  });
}