// a API não tem "visto": o front guarda por usuário até onde o sino já foi aberto
export interface Visto {
  em: string;
  extra: number;
}

const chave = (usuario: string) => `nm.sino.visto.${usuario}`;

export function lerVisto(usuario: string | undefined): Visto | undefined {
  if (usuario === undefined) return undefined;
  try {
    const v: unknown = JSON.parse(localStorage.getItem(chave(usuario)) ?? "null");
    if (typeof v === "object" && v !== null && "em" in v && "extra" in v) {
      const { em, extra } = v;
      if (typeof em === "string" && typeof extra === "number") return { em, extra };
    }
  } catch {
    // valor corrompido conta como nunca visto
  }
  return undefined;
}

export function gravarVisto(usuario: string, visto: Visto) {
  localStorage.setItem(chave(usuario), JSON.stringify(visto));
}

// avisos mais novos que o último visto; sem visto, conta todos os abertos
export function contarNaoVistos(
  criados: string[],
  abertos: number,
  extra: number,
  visto: Visto | undefined,
) {
  if (visto === undefined) return abertos + extra;
  return (
    criados.filter((c) => Date.parse(c) > Date.parse(visto.em)).length +
    Math.max(0, extra - visto.extra)
  );
}
