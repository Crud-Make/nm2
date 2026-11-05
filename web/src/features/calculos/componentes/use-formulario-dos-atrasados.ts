import { useState } from "react";

import type { CamposLidos } from "./use-leitura-do-documento";
import { useCalcularAtrasados, type EntradaDeAtrasados, type ErroDoCalculo } from "../api/calculos";
import { hojeBr, paraCentavos, paraIso } from "../formatacao";

export type Momento = "inicial" | "em_curso";

// nomes iguais aos campos do contrato, para o 422 com `campo` cair no lugar certo
export interface Textos {
  dib: string;
  rmiCentavos: string;
  dataAjuizamento: string;
  dataCitacao: string;
  dataFinal: string;
  jaRecebidoCentavos: string;
  salarioMinimoCentavos: string;
}
export type NomeDoCampo = keyof Textos;
type Erro = { campo: NomeDoCampo; mensagem: string };

function datas(t: Textos, momento: Momento) {
  return {
    dib: paraIso(t.dib),
    dataFinal: paraIso(t.dataFinal),
    dataAjuizamento: paraIso(t.dataAjuizamento),
    // na inicial não há citação, e sem citação não há juros (Súmula 204 do STJ)
    dataCitacao: momento === "inicial" ? null : paraIso(t.dataCitacao),
  };
}

function montar(t: Textos, momento: Momento, chaves: Chaves): EntradaDeAtrasados | Erro {
  const d = datas(t, momento);
  const rmi = paraCentavos(t.rmiCentavos);
  const minimo = paraCentavos(t.salarioMinimoCentavos);
  if (d.dib === null) return { campo: "dib", mensagem: "Informe a DIB no formato dia/mês/ano." };
  if (rmi === null || rmi < 1)
    return { campo: "rmiCentavos", mensagem: "Informe a renda mensal inicial (RMI)." };
  if (d.dataAjuizamento === null) {
    const texto =
      momento === "inicial" ? "a data prevista para protocolar" : "a data do ajuizamento";
    return {
      campo: "dataAjuizamento",
      mensagem: `Informe ${texto}: é dela que sai a prescrição de cinco anos.`,
    };
  }
  if (momento === "em_curso" && d.dataCitacao === null) {
    return {
      campo: "dataCitacao",
      mensagem: "Informe a data da citação, ou volte para o modo de petição inicial.",
    };
  }
  if (d.dataFinal === null)
    return { campo: "dataFinal", mensagem: "Informe até quando o cálculo deve ir." };
  return {
    ...d,
    dib: d.dib,
    dataFinal: d.dataFinal,
    dataAjuizamento: d.dataAjuizamento,
    rmiCentavos: rmi,
    jaRecebidoCentavos: paraCentavos(t.jaRecebidoCentavos) ?? 0,
    salarioMinimoCentavos: minimo === null || minimo < 1 ? undefined : minimo,
    ...chaves,
  };
}

interface Chaves {
  incluirDecimoTerceiro: boolean;
  noSalarioMinimo: boolean;
}

function textosIniciais(): Textos {
  return {
    dib: "",
    rmiCentavos: "",
    dataAjuizamento: hojeBr(),
    dataCitacao: "",
    dataFinal: hojeBr(),
    jaRecebidoCentavos: "0",
    salarioMinimoCentavos: "",
  };
}

function erroDoCampo(campo: NomeDoCampo, local: Erro | null, servidor: ErroDoCalculo | null) {
  if (local?.campo === campo) return local.mensagem;
  return servidor?.campo === campo ? servidor.message : undefined;
}

export function useFormularioDosAtrasados() {
  const [momento, setMomento] = useState<Momento>("inicial");
  const [textos, setTextos] = useState<Textos>(textosIniciais);
  const [chaves, setChaves] = useState<Chaves>({
    incluirDecimoTerceiro: true,
    noSalarioMinimo: false,
  });
  const [erroLocal, setErroLocal] = useState<Erro | null>(null);
  const calculo = useCalcularAtrasados();

  const calcular = () => {
    const entrada = montar(textos, momento, chaves);
    if ("campo" in entrada) return setErroLocal(entrada);
    setErroLocal(null);
    calculo.mutate(entrada);
  };
  const mudarTexto = (campo: NomeDoCampo, valor: string) =>
    setTextos((t) => ({ ...t, [campo]: valor }));
  // C9: só sobrescreve o que veio do documento; o resultado antigo deixa de valer
  const preencher = (lidos: CamposLidos) => {
    setTextos((t) => ({ ...t, ...lidos }));
    setErroLocal(null);
    calculo.reset();
  };
  const servidor = calculo.error;
  const erroDo = (campo: NomeDoCampo) => erroDoCampo(campo, erroLocal, servidor);
  const ehDoCampo = servidor?.campo !== undefined && servidor.campo in textos;

  return {
    momento,
    setMomento,
    textos,
    mudarTexto,
    preencher,
    chaves,
    setChaves,
    calcular,
    calculo,
    erroDo,
    erroGeral: servidor !== null && !ehDoCampo ? servidor : null,
  };
}

export type FormularioDosAtrasados = ReturnType<typeof useFormularioDosAtrasados>;
