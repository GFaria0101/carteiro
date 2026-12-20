-- Somente no perfil "local". Chaves: "loja-demo-key" e "probe-demo-key".
INSERT INTO api_client (id, name, key_hash) VALUES
    ('7b4f0e0a-6a39-4c5e-9a62-1f1d2a5e0c01', 'loja', encode(sha256('loja-demo-key'::bytea), 'hex')),
    ('7b4f0e0a-6a39-4c5e-9a62-1f1d2a5e0c02', 'probe', encode(sha256('probe-demo-key'::bytea), 'hex'))
ON CONFLICT (id) DO NOTHING;
