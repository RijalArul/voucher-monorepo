export interface Aircraft {
  code: string;
  name: string;
  rowStart: number;
  rowEnd: number;
  seatLetters: string;
}

export interface CheckRequest {
  flightNumber: string;
  date: string;
}

export interface CheckResponse {
  exists: boolean;
}

export interface GenerateRequest {
  name: string;
  id: string;
  flightNumber: string;
  date: string;
  aircraft: string;
}

export interface GenerateResponse {
  success: boolean;
  seats: string[];
}
