import { useEffect, useMemo, useState } from "react";
import {
  Button,
  Card,
  Checkbox,
  Flex,
  Input,
  List,
  Space,
  Typography,
  message,
} from "antd";
import { DeleteOutlined, PlusOutlined } from "@ant-design/icons";

type Todo = {
  id: number;
  title: string;
  completed: boolean;
  createdAt: string;
};

const configuredApiUrl = (import.meta.env.VITE_API_URL ?? "").trim();
const API_URL = configuredApiUrl || "http://localhost:8080";

export function App() {
  const [messageApi, contextHolder] = message.useMessage();
  const [todos, setTodos] = useState<Todo[]>([]);
  const [loading, setLoading] = useState(false);
  const [title, setTitle] = useState("");
  const [submitting, setSubmitting] = useState(false);

  const remaining = useMemo(() => todos.filter((t) => !t.completed).length, [todos]);

  async function loadTodos() {
    setLoading(true);
    try {
      const res = await fetch(`${API_URL}/api/todos`);
      if (!res.ok) {
        throw new Error("Не удалось загрузить задачи");
      }
      const data = (await res.json()) as Todo[];
      setTodos(data);
    } catch (error) {
      void messageApi.error((error as Error).message);
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    void loadTodos();
  }, []);

  async function createTodo() {
    if (!title.trim()) {
      void messageApi.warning("Введите название задачи");
      return;
    }

    setSubmitting(true);
    try {
      const res = await fetch(`${API_URL}/api/todos`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ title: title.trim() }),
      });
      if (!res.ok) {
        throw new Error("Не удалось создать задачу");
      }
      setTitle("");
      await loadTodos();
    } catch (error) {
      void messageApi.error((error as Error).message);
    } finally {
      setSubmitting(false);
    }
  }

  async function toggleTodo(todo: Todo, checked: boolean) {
    try {
      const res = await fetch(`${API_URL}/api/todos/${todo.id}`, {
        method: "PATCH",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ completed: checked }),
      });
      if (!res.ok) {
        throw new Error("Не удалось обновить задачу");
      }
      await loadTodos();
    } catch (error) {
      void messageApi.error((error as Error).message);
    }
  }

  async function removeTodo(id: number) {
    try {
      const res = await fetch(`${API_URL}/api/todos/${id}`, {
        method: "DELETE",
      });
      if (!res.ok) {
        throw new Error("Не удалось удалить задачу");
      }
      await loadTodos();
    } catch (error) {
      void messageApi.error((error as Error).message);
    }
  }

  return (
      <>
        {contextHolder}
      <div className="page-bg">
        <Card className="todo-card">
          <Space direction="vertical" size={20} style={{ width: "100%" }}>
            <Typography.Title level={2} style={{ margin: 0 }}>
              Todo List
            </Typography.Title>
            <Typography.Text type="secondary">Осталось: {remaining}</Typography.Text>

            <Flex gap={8}>
              <Input
                placeholder="Новая задача"
                value={title}
                onChange={(e) => setTitle(e.target.value)}
                onPressEnter={() => {
                  void createTodo();
                }}
              />
              <Button
                type="primary"
                icon={<PlusOutlined />}
                loading={submitting}
                onClick={() => {
                  void createTodo();
                }}
              >
                Добавить
              </Button>
            </Flex>

            <List
              loading={loading}
              dataSource={todos}
              locale={{ emptyText: "Список задач пуст" }}
              renderItem={(item) => (
                <List.Item
                  actions={[
                    <Button
                      danger
                      type="text"
                      icon={<DeleteOutlined />}
                      onClick={() => {
                        void removeTodo(item.id);
                      }}
                    >
                      Удалить
                    </Button>,
                  ]}
                >
                  <Checkbox
                    checked={item.completed}
                    onChange={(e) => {
                      void toggleTodo(item, e.target.checked);
                    }}
                  >
                    <Typography.Text delete={item.completed}>{item.title}</Typography.Text>
                  </Checkbox>
                </List.Item>
              )}
            />
          </Space>
        </Card>
      </div>
    </>
  );
}
