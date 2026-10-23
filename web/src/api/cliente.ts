import createClient from "openapi-fetch";

import type { paths } from "./esquema";

export const cliente = createClient<paths>({
  // URL absoluta porque o Request do Node (testes) não aceita caminho relativo
  baseUrl: window.location.origin,
  // resolve o fetch global na hora da chamada, não na criação, para o MSW dos testes interceptar
  fetch: (requisicao) => fetch(requisicao),
});
