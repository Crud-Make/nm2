const DATA = new Intl.DateTimeFormat("pt-BR", {
  dateStyle: "long",
  timeZone: "America/Sao_Paulo",
});

export function dataPorExtenso(iso: string): string {
  return DATA.format(new Date(iso));
}

export function nomesDiferem(cadastrado: string, lido: string | undefined): boolean {
  if (lido === undefined || lido.trim() === "") return false;
  return lido.trim().toLocaleLowerCase("pt-BR") !== cadastrado.trim().toLocaleLowerCase("pt-BR");
}

export function linkAbsoluto(caminho: string): string {
  if (caminho.startsWith("http://") || caminho.startsWith("https://")) return caminho;
  const prefixo = caminho.startsWith("/") ? "" : "/";
  return `${window.location.origin}${prefixo}${caminho}`;
}

export function simNao(valor: boolean | undefined): string {
  if (valor === undefined) return "—";
  return valor ? "Sim" : "Não";
}

// Brasil sem horário de verão desde 2019: America/Sao_Paulo é sempre -03:00
export function instante(data: string, hora: string): string {
  return `${data}T${hora}:00-03:00`;
}

export function nota(valor: number | undefined): string {
  if (valor === undefined) return "—";
  return valor.toLocaleString("pt-BR", { maximumFractionDigits: 1 });
}

export const TRANSCRICAO_MAX = 204800;
