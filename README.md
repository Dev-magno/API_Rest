# API_Rest - Client Management

API REST desenvolvida em Go utilizando o framework Gorilla Mux, com foco no gerenciamento de **clientes**.  
Permite realizar operações de **CRUD** (Create, Read, Update, Delete) através de requisições HTTP, ideal para testes via **Postman** ou integração com sistemas externos.

---

## 🚀 Funcionalidades

- Criar cliente  
- Listar todos os clientes  
- Buscar cliente por ID  
- Atualizar cliente existente  
- Deletar cliente

---

## 🛠️ Tecnologias utilizadas

- [Go (Golang)](https://golang.org/)
- [Gorilla Mux](https://github.com/gorilla/mux)
- JSON
- HTTP

---

## 📁 Estrutura do projeto

```
├── go.mod
├── go.sum
├── handlers
│   └── clientHandler.go
├── main.go
└── models
    └── client.go
```
## 📂 Estrutura de Endpoints

| Método | Endpoint         | Descrição                  |
|--------|------------------|----------------------------|
| GET    | `/clients`       | Lista todos os clientes    |
| GET    | `/clients/{id}`  | Busca cliente por ID       |
| POST   | `/clients`       | Cria um novo cliente       |
| PUT    | `/clients/{id}`  | Atualiza cliente existente |
| DELETE | `/clients/{id}`  | Remove cliente             |

---

## 🧠 Observação sobre persistência

> ⚠️ **Importante:** Esta API utiliza armazenamento **em memória**, ou seja, os dados dos clientes são mantidos apenas enquanto o servidor estiver em execução.  
> Ao reiniciar o servidor, todos os dados cadastrados serão perdidos.  
> Para persistência real, recomenda-se integrar com um banco de dados como PostgreSQL, MySQL ou SQLite.

---

## 🧪 Testes com Postman
Você pode testar todos os endpoints usando o [Postman](https://www.postman.com/).  
Aqui está um exemplo de corpo para requisição **POST**:
```json
[
  {
    "name": "Ana Costa",
    "email": "ana.costa@email.com",
    "phone": 11912345678
  }
]
```
## ▶️ Como rodar o projeto localmente

**1. Clone o repositório:**
```
git clone https://github.com/Dev-magno/API_Rest.git
cd API_Rest
```
**2. Inicialize o módulo Go (caso ainda não esteja configurado):**
```
go mod init github.com/Dev-magno/API_Rest
go mod tidy
```
**3. Execute o servidor:**
```
go run main.go
```
**4. A API estará disponível em:**
```
http://localhost:8000
```
---

## 📌 Observação

Este projeto é uma **API básica em Go**, desenvolvida como parte de um **desafio da plataforma DIO** no curso de **Go (Golang)**.  
Não possui autenticação ou persistência em banco de dados — o foco é demonstrar os conceitos fundamentais de uma API REST utilizando Gorilla Mux.

