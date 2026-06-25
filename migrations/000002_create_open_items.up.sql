CREATE TABLE IF NOT EXISTS open_items (
    openitemid    BIGINT PRIMARY KEY,
    custid        VARCHAR(50),
    councilid     VARCHAR(100),
    parkingid     VARCHAR(100),
    transid       VARCHAR(100),
    reloadid      VARCHAR(100),
    doctype       CHAR(1),
    docdate       TIMESTAMPTZ,
    doctime       BIGINT,
    drcr          CHAR(1),
    credate       TIMESTAMPTZ,
    lastupd       BIGINT,
    lastusr       VARCHAR(50),
    docamt        NUMERIC(15, 2),
    postdate      TIMESTAMPTZ,
    channel       VARCHAR(50),
    fromtype      VARCHAR(50),
    gstamt        NUMERIC(15, 2),
    gstrate       NUMERIC(10, 4),
    convfee       NUMERIC(15, 2),
    subcouncilid  VARCHAR(100),
    refnum        VARCHAR(100),
    flag          CHAR(1)
);

CREATE INDEX IF NOT EXISTS idx_open_items_custid     ON open_items (custid);
CREATE INDEX IF NOT EXISTS idx_open_items_transid    ON open_items (transid);
CREATE INDEX IF NOT EXISTS idx_open_items_councilid  ON open_items (councilid);
CREATE INDEX IF NOT EXISTS idx_open_items_docdate    ON open_items (docdate);
