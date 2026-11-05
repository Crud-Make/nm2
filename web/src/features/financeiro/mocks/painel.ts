import { http, HttpResponse } from "msw";

import type { PainelFinanceiro } from "../api/painel";

// painel zerado para os testes da tela que não olham o painel
export const painelZerado: PainelFinanceiro = {
  periodo: "mensal",
  inicio: "2026-11-01",
  fim: "2026-11-30",
  recebidoCentavos: 0,
  previstoCentavos: 0,
  variacaoPercentual: null,
  proximosSeteDiasCentavos: 0,
  atrasadoCentavos: 0,
  atrasadoClientes: 0,
  agenda: [],
  serie: [],
  meta: null,
};

export const painelVazio = http.get("*/v1/financeiro/painel", () =>
  HttpResponse.json(painelZerado),
);

// recebíveis da semana sem parcela, montados junto com o painel
export const semanaVazia = http.get("*/v1/parcelas", () =>
  HttpResponse.json({ itens: [], total: 0 }),
);

// nenhum comprovante a confirmar, para os testes da tela que não olham essa lista
export const comprovantesVazios = http.get("*/v1/comprovantes", () =>
  HttpResponse.json({ itens: [] }),
);
