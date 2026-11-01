import { useState } from "react";

import { useCalcularPrazo } from "../api/calculos";
import { paraIso, type Beneficio, type Forma } from "../formatacao";

export interface ChavesDoPrazo {
  emDiasUteis: boolean;
  processoEletronico: boolean;
  incluirForenses: boolean;
  incluirSuspensaoDeFimDeAno: boolean;
}

interface ErroLocal {
  campo: "data" | "dias";
  mensagem: string;
}

function validar(data: string, dias: string): ErroLocal | { iso: string; n: number } {
  const iso = paraIso(data);
  if (iso === null) {
    return {
      campo: "data",
      mensagem: "Escreva a data no formato dia/mês/ano, por exemplo 02/09/2026.",
    };
  }
  const n = Number(dias);
  if (!n || n < 1 || n > 3650) {
    return { campo: "dias", mensagem: "O prazo precisa ser um número de dias entre 1 e 3650." };
  }
  return { iso, n };
}

export function useFormularioDoPrazo() {
  const [data, setData] = useState("");
  const [forma, setForma] = useState<Forma>("djen_disponibilizacao");
  const [dias, setDias] = useState("15");
  const [beneficio, setBeneficio] = useState<Beneficio>("nenhum");
  const [chaves, setChaves] = useState<ChavesDoPrazo>({
    emDiasUteis: true,
    processoEletronico: true,
    incluirForenses: true,
    incluirSuspensaoDeFimDeAno: true,
  });
  const [erroLocal, setErroLocal] = useState<ErroLocal | null>(null);
  const calculo = useCalcularPrazo();

  const calcular = () => {
    const v = validar(data, dias);
    if ("campo" in v) return setErroLocal(v);
    setErroLocal(null);
    calculo.mutate({ data: v.iso, forma, dias: v.n, beneficio, ...chaves });
  };

  const servidor = calculo.error;
  const erroDo = (campo: "data" | "dias") =>
    erroLocal?.campo === campo
      ? erroLocal.mensagem
      : servidor?.campo === campo
        ? servidor.message
        : undefined;
  const erroGeral =
    servidor !== null && servidor.campo !== "data" && servidor.campo !== "dias"
      ? servidor.message
      : undefined;

  return {
    valores: { data, forma, dias, beneficio, chaves },
    mudar: { setData, setForma, setDias, setBeneficio, setChaves },
    calcular,
    calculo,
    erroDo,
    erroGeral,
  };
}

export type FormularioDoPrazo = ReturnType<typeof useFormularioDoPrazo>;
