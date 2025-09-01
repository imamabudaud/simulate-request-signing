# Request signing purposes

When doing integration with thirdparty, one might need to sign the request payload as embedded attributes. You might be thinking this is for the security purpose, but actually it solves more problems than just security, some to names:
* Authenticity, it ensures only the owner of private key is the one that initiate the request
* Integrity, as we employ logging in production infra, request payload might be one of things that being logged. With signing, the mathematical properties of it ensure that changing the payload attribute(even one byte, like space or dot) without changing the signature, would make the signature invalid. Thus from the upstream party, can reject that request due to data integrity (signature) is not match.
* Trust establishment without shared secret. When two parties doing integration and it need some secret to encrypt/sign some payload, avoiding using shared secret is possible using assymetrics cryptography: public/private key. Party A will share their "public key pubA" to party B, and viceversa, party B will share its "public key pubB" to party A. Public key leakage is not something to be affraid of, as in the name "public", it is not secret, but the mathematical properties of it ensure the functionality is guaranteed.

# Simulation

## service-dona
dona is ewallet service, one of their product is to do topup to their wallet via open api: `POST /v1.0/emoney/topup.htm`. One of the signature in the header, `X-SIGNATURE`, some part of the payload is:
```
  "customerNumber": "6281200001234",
  "amount": {
    "value": 10000,
    "currency": "IDR"
  }
```
with the signature, if your employee has access to the logs in production and try change the payload into their phone no (without regenerating the X-SIGNATURE header):
```
  "customerNumber": "6281200005555",
  "amount": {
    "value": 10000,
    "currency": "IDR"
  }
```
It will be rejected by dona open api, due to characteristic of signature: `data integrity`.

### Specs
* located on `/openapi-dona'
* run on port `9000`

### Topup api
* use `dona_topup` as table for recording topup transaction
* expose `/v1.0/emoney/topup.htm` endpoint, for topup with parameter:
** partnerReferenceNo (parter order/transaction id)
** customerNumber (phone)
** amount (with .00 comma)
* it also requires X-SIGNATURE header, that is signature of jsonpayload (minified)
* it also requires X-PARTNER-ID header, for validating client-id
* have sdk in go to generate signature at `/openapi-dana/pkg/security` with parameters:
** `payload` string of body payload
** `privateKey` string pkcs#8 private key
it will return signature string
* for topup api, if success, it return response in this structure:
** responseCode, 2003800 for success, 4003800 for error, 4013800 for error due to signature validity, 4033814 if deposit is not sufficient.

### Member api
* have `dona_members` that stores their member/customer data, including the balance.
* expose `POST /v1.0/simulation/init-member` to initialize member data, the parameters:
** phoneNumber, 
** balance, if empty, will be set 100000.00
* for the sake of simulation, once the members is generated, it will also copy the members into koperasi members, especially the phoneNumber, since we need to ensure the topup api will find the phone number
* expose `GET /v1.0/simulation/members`, that list all members in database

### Partner api
it then insert to `dona_members` and return the result, 'id' (internal-id, uuid7), phoneNumber, balance
* it has partner data that integrates with dona, in `dona_partners` with these attributes:
** partner_id, random uuidv7
** deposit_balance, deposit balance that will be used on topup
** public_key, public key for validating signature
* it expose `POST /v1.0/simulation/init-partner` with no parameter, then it will generate partner and return response attributes:
** partner_id
** deposit_balance
** public_key
** private_key (pkcs#8, pem format, not sure if need to be encoded in base64, you tell me)
internally, it will generate public and private key, but store the public key only, and return private key as response and store the data to its table

### Security api
* it expose `POST /simulation/sign` with anykind of payload json with X-SIGNATURE and X-PARTNER-ID headers, then it will validate the signature validity based on that payload, it only return http status 200 if ok, 400 if not valid

## service-koperasi
this is koperasi service. one of the capability is to give allowance to their members. it will use dona open api to topup their member based on member grade. 
* run on port 8000

### Allowance api
* expose `/allowance/transfer` with parameters:
** phoneNumber
* then it will hit dona topup api with amount of `10000.00`, it will return response from dona, not only that, it will also print the request payload to stdout, including the X-SIGNATURE and X-PARTNER-ID

## Tooling
* located on `/tooling`
* can run `/tooling/main.go resetdb` to reset all tables (drop and recreate)
* can run `/tooling/main.go simulate 10`, will do these:
** post init-partner api, then keep the partner_id, and private_key for next operations (print the response to stdout, in good format (easy to copy and paste))
** post init-member, then keep the members phone numbers
** foreach phone numbers (member), call allowance transfer api, print the request payload to stdout (include the partner and signature header values)
** when receive insufficient balance, stop


# Technical stack
* go 1.24
* slog as logger
* godotenv as env loader
* git with .gitignore with predefined values (.env ignored)
* 

