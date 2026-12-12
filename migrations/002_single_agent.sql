CREATE UNIQUE INDEX accounts_single_agent ON accounts(role) WHERE role = 'agent';
