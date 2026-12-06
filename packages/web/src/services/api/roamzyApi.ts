import { apiClient } from "./client";

export interface RoamzyStatus {
  agents_paused?: boolean;
  purchases_paused?: boolean;
  reason?: string | null;
}

export interface RoamzyCountry {
  slug: string;
  name: string;
  iso_alpha_2?: string;
  flag?: string;
  rate_usdt_per_mb?: number;
  rate_usdt_per_gb?: number;
  zone?: string;
}

export interface RoamzyPaymentOption {
  code: string;
  stablecoin: string;
  network: string;
  display?: string;
  recommended?: boolean;
}

export interface RoamzyCatalog {
  countries: RoamzyCountry[];
  coverage?: { total_countries?: number };
}

export interface RoamzyPaymentOptions {
  minimum_usdt?: number;
  options: RoamzyPaymentOption[];
}

export interface RoamzyEstimate {
  result?: {
    amount_usdt?: number;
    rate_usdt_per_mb?: number;
    min_topup_usdt?: number;
    must_top_up_at_least?: number;
  };
}

export const roamzyApi = {
  status: () => apiClient.get<unknown, RoamzyStatus>("/api/roamzy/status"),
  countries: () => apiClient.get<unknown, RoamzyCatalog>("/api/roamzy/countries"),
  paymentOptions: () =>
    apiClient.get<unknown, RoamzyPaymentOptions>("/api/roamzy/payment-options"),
  estimate: (country_slug: string, mb_estimated: number) =>
    apiClient.post<unknown, RoamzyEstimate>("/api/roamzy/estimate", {
      country_slug,
      mb_estimated,
    }),
};
