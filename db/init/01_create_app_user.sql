-- Step 01: create app user

\set migrator_user migrator
\set app_user app
\set app_db powder

\getenv app_user APP_DB_USER
\getenv app_pw APP_DB_PASSWORD
\getenv app_db APP_DB
\getenv migrator_user MIGRATOR_DB_USER
\getenv migrator_pw MIGRATOR_DB_PASSWORD

-- create application and migration users
create user :"app_user" with password :'app_pw';
create user :"migrator_user" with password :'migrator_pw';

-- create application db, then connect to it
create database :"app_db" owner :"migrator_user";
\c :"app_db"

-- migration user will be the owner of the schema
alter schema public owner to :"migrator_user";

-- define readonlt and readwrite roles
create role readonly NOLOGIN;
create role readwrite NOLOGIN;
grant usage on schema public to readonly;

-- for all objects created by migrator user, grant these perms
alter default privileges for role :"migrator_user" in schema public
  grant select on tables to readonly;
alter default privileges for role :"migrator_user" in schema public
  grant insert, update, delete on tables to readwrite;
alter default privileges for role :"migrator_user" in schema public
  grant select on sequences to readonly;
alter default privileges for role :"migrator_user" in schema public
  grant usage on sequences to readwrite;

-- role inehritance
grant readonly to readwrite;
grant readwrite to :"app_user";


-- lock down db connections
revoke connect on database :"app_db" from public;
grant connect on database :"app_db" to readonly;
