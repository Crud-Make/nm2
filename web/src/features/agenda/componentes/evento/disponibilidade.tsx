import { useState } from "react";

import { Button } from "@/ui/button";

import { ConfigDoAgendamento } from "../config-do-agendamento";
import { HorarioDaPessoa } from "./horario-da-pessoa";
import { Janela } from "./janela";

// painel lateral com a mesma configuração da spec 047 (lê e salva /v1/agenda/config) e o horário de cada pessoa
export function Disponibilidade({ admin, euId }: { admin: boolean; euId: string }) {
  const [aberto, setAberto] = useState(false);
  return (
    <>
      <Button variante="contorno" onClick={() => setAberto(true)}>
        Disponibilidade
      </Button>
      {aberto && (
        <Janela titulo="Disponibilidade" lateral aoFechar={() => setAberto(false)}>
          <HorarioDaPessoa admin={admin} euId={euId} />
          <ConfigDoAgendamento admin={admin} />
        </Janela>
      )}
    </>
  );
}
