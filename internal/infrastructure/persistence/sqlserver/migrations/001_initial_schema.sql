USE maskansso;
GO

-- Users table
IF NOT EXISTS (SELECT * FROM sys.objects WHERE object_id = OBJECT_ID(N'[dbo].[users]') AND type in (N'U'))
BEGIN
    CREATE TABLE [dbo].[users] (
        [id] UNIQUEIDENTIFIER NOT NULL PRIMARY KEY DEFAULT NEWID(),
        
        -- Required fields
        [birth_date] DATETIME2 NOT NULL DEFAULT GETUTCDATE(),
        [mobile_number] NVARCHAR(20) NOT NULL,
        [national_identity_code] NVARCHAR(20) NOT NULL,
        [password_hash] NVARCHAR(500) NULL,
        
        -- Optional personal info
        [first_name] NVARCHAR(100) NULL,
        [last_name] NVARCHAR(100) NULL,
        [father_name] NVARCHAR(100) NULL,
        [gender] NVARCHAR(20) NULL,
        [death_status] NVARCHAR(50) NULL,
        
        -- Optional ID fields
        [id_serie] NVARCHAR(50) NULL,
        [id_serial] NVARCHAR(50) NULL,
        [certificate_number] NVARCHAR(50) NULL,
        
        -- Optional contact
        [email] NVARCHAR(255) NULL,
        
        -- Status fields
        [phone_number_confirmed] BIT NOT NULL DEFAULT 0,
        [is_active] BIT NOT NULL DEFAULT 1,
        [last_login_at] DATETIME2 NULL,
        
        -- Verification fields
        [shahkar_verification] BIT NOT NULL DEFAULT 0,
        [nid_verification] BIT NOT NULL DEFAULT 0,
        
        -- Timestamps
        [created_at] DATETIME2 NOT NULL DEFAULT GETUTCDATE(),
        [updated_at] DATETIME2 NOT NULL DEFAULT GETUTCDATE()
    );
    
    CREATE INDEX IX_users_mobile_number ON [dbo].[users]([mobile_number]);
    CREATE INDEX IX_users_national_identity_code ON [dbo].[users]([national_identity_code]);
    CREATE INDEX IX_users_email ON [dbo].[users]([email]);
    CREATE INDEX IX_users_is_active ON [dbo].[users]([is_active]);
END
GO

-- Sessions table
IF NOT EXISTS (SELECT * FROM sys.objects WHERE object_id = OBJECT_ID(N'[dbo].[sessions]') AND type in (N'U'))
BEGIN
    CREATE TABLE [dbo].[sessions] (
        [id] UNIQUEIDENTIFIER NOT NULL PRIMARY KEY DEFAULT NEWID(),
        [user_id] UNIQUEIDENTIFIER NOT NULL,
        [refresh_token_hash] NVARCHAR(255) NOT NULL,
        [expires_at] DATETIME2 NOT NULL,
        [revoked_at] DATETIME2 NULL,
        [ip_address] NVARCHAR(45) NULL,
        [user_agent] NVARCHAR(500) NULL,
        [created_at] DATETIME2 NOT NULL DEFAULT GETUTCDATE(),
        [updated_at] DATETIME2 NOT NULL DEFAULT GETUTCDATE(),
        FOREIGN KEY ([user_id]) REFERENCES [dbo].[users]([id]) ON DELETE CASCADE
    );
    
    CREATE INDEX IX_sessions_user_id ON [dbo].[sessions]([user_id]);
    CREATE INDEX IX_sessions_refresh_token_hash ON [dbo].[sessions]([refresh_token_hash]);
    CREATE INDEX IX_sessions_expires_at ON [dbo].[sessions]([expires_at]);
END
GO

-- Audit events table
IF NOT EXISTS (SELECT * FROM sys.objects WHERE object_id = OBJECT_ID(N'[dbo].[audit_events]') AND type in (N'U'))
BEGIN
    CREATE TABLE [dbo].[audit_events] (
        [id] UNIQUEIDENTIFIER NOT NULL PRIMARY KEY DEFAULT NEWID(),
        [user_id] UNIQUEIDENTIFIER NULL,
        [action] NVARCHAR(100) NOT NULL,
        [resource] NVARCHAR(100) NOT NULL,
        [resource_id] UNIQUEIDENTIFIER NULL,
        [ip_address] NVARCHAR(45) NULL,
        [user_agent] NVARCHAR(500) NULL,
        [request_id] NVARCHAR(100) NULL,
        [metadata] NVARCHAR(MAX) NULL,
        [success] BIT NOT NULL DEFAULT 1,
        [error] NVARCHAR(MAX) NULL,
        [timestamp] DATETIME2 NOT NULL DEFAULT GETUTCDATE()
    );
    
    CREATE INDEX IX_audit_events_user_id ON [dbo].[audit_events]([user_id]);
    CREATE INDEX IX_audit_events_action ON [dbo].[audit_events]([action]);
    CREATE INDEX IX_audit_events_resource ON [dbo].[audit_events]([resource]);
    CREATE INDEX IX_audit_events_timestamp ON [dbo].[audit_events]([timestamp]);
END
GO
