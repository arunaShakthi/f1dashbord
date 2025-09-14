from flask import Flask, jsonify, request
from flask_cors import CORS
import redis
import os
import fastf1
import pandas as pd
from datetime import datetime
import json
from dotenv import load_dotenv
import logging

from data_extractor import FastF1DataExtractor
from data_pipeline import DataProcessingPipeline
from models import to_dict

# Load environment variables
load_dotenv()

app = Flask(__name__)
CORS(app)

# Initialize Redis
redis_url = os.getenv('REDIS_URL', 'redis://localhost:6379')
try:
    redis_client = redis.from_url(redis_url)
    redis_client.ping()
    print("✅ Redis connected successfully")
except Exception as e:
    print(f"⚠️  Redis connection failed: {e}")
    redis_client = None

# Configure logging
logging.basicConfig(level=logging.INFO)
logger = logging.getLogger(__name__)

# Initialize FastF1 data extractor
cache_dir = os.getenv('FASTF1_CACHE_DIR', './cache')
extractor = FastF1DataExtractor(cache_dir=cache_dir, redis_client=redis_client)

# Initialize data processing pipeline
database_params = {
    'host': os.getenv('DB_HOST', 'localhost'),
    'port': int(os.getenv('DB_PORT', '5432')),
    'database': os.getenv('DB_NAME', 'f1_dashboard'),
    'user': os.getenv('DB_USER', 'postgres'),
    'password': os.getenv('DB_PASSWORD', 'password')
}
pipeline = DataProcessingPipeline(database_params, redis_client)

@app.route('/health')
def health():
    """Health check endpoint"""
    return jsonify({
        "status": "ok", 
        "service": "python-fastf1",
        "fastf1_version": fastf1.__version__,
        "redis_connected": redis_client is not None
    })

@app.route('/races')
def get_races():
    """Get list of available races/sessions"""
    try:
        year = int(request.args.get('year', 2024))
        logger.info(f"Fetching races for year {year}")
        
        # Use the data extractor
        races = extractor.get_season_schedule(year)
        
        # Convert to API format
        races_data = []
        for race in races:
            race_data = {
                "id": race.id,
                "name": race.name,
                "track": race.track,
                "country": race.country,
                "country_code": race.country_code,
                "date": race.date.isoformat() if race.date else None,
                "session_type": race.session_type,
                "weather": to_dict(race.weather),
                "status": race.status,
                "sessions": ["FP1", "FP2", "FP3", "Q", "R"]  # Standard F1 sessions
            }
            races_data.append(race_data)
        
        result = {"races": races_data, "total": len(races_data), "year": year}
        return jsonify(result)
        
    except Exception as e:
        logger.error(f"Failed to fetch races: {e}")
        return jsonify({"error": str(e), "message": "Failed to fetch races"}), 500

@app.route('/race/<race_id>/overview')
def get_race_overview(race_id):
    """Get race overview with session info and weather"""
    try:
        year = int(request.args.get('year', 2024))
        session_type = request.args.get('session', 'R')
        logger.info(f"Fetching race overview for {year} race {race_id} session {session_type}")
        
        # Use the data extractor
        race_data = extractor.get_race_data(year, int(race_id), session_type)
        
        if not race_data:
            return jsonify({"error": "Race not found", "message": f"No data found for race {race_id}"}), 404
        
        overview = {
            "race_id": race_data.id,
            "name": race_data.name,
            "track": race_data.track,
            "country": race_data.country,
            "country_code": race_data.country_code,
            "session_type": race_data.session_type,
            "date": race_data.date.isoformat() if race_data.date else None,
            "weather": to_dict(race_data.weather),
            "status": race_data.status
        }
        
        return jsonify(overview)
        
    except Exception as e:
        logger.error(f"Failed to fetch race overview for race {race_id}: {e}")
        return jsonify({"error": str(e), "message": f"Failed to fetch race overview for race {race_id}"}), 500

@app.route('/race/<race_id>/drivers')
def get_drivers(race_id):
    """Get driver standings for a race"""
    try:
        year = int(request.args.get('year', 2024))
        session_type = request.args.get('session', 'R')
        logger.info(f"Fetching drivers for {year} race {race_id} session {session_type}")
        
        # Use the data extractor
        drivers = extractor.get_drivers_data(year, int(race_id), session_type)
        
        if not drivers:
            return jsonify({"error": "No drivers data available", "message": f"No drivers found for race {race_id}"}), 404
        
        # Convert to API format
        drivers_data = []
        for driver in drivers:
            driver_data = {
                "id": driver.id,
                "name": driver.name,
                "abbreviation": driver.abbreviation,
                "team": driver.team,
                "number": driver.number,
                "position": driver.position,
                "points": driver.points,
                "time": driver.time,
                "status": driver.status,
                "nationality": driver.nationality
            }
            drivers_data.append(driver_data)
        
        result_data = {"drivers": drivers_data, "total": len(drivers_data)}
        return jsonify(result_data)
        
    except Exception as e:
        logger.error(f"Failed to fetch drivers for race {race_id}: {e}")
        return jsonify({"error": str(e), "message": f"Failed to fetch drivers for race {race_id}"}), 500

@app.route('/race/<race_id>/constructors')
def get_constructors(race_id):
    """Get constructor standings for a race"""
    try:
        # Check cache first
        cache_key = f"constructors_{race_id}"
        if redis_client:
            cached = redis_client.get(cache_key)
            if cached:
                return jsonify(json.loads(cached))
        
        session_type = request.args.get('session', 'R')
        session = fastf1.get_session(2024, int(race_id), session_type)
        session.load()
        
        if session.results is None:
            return jsonify({"error": "No results available for this session"}), 404
        
        # Group by team
        team_results = {}
        for idx, result in session.results.iterrows():
            team = result['TeamName']
            if team not in team_results:
                team_results[team] = {
                    "name": team,
                    "drivers": [],
                    "points": 0,
                    "best_position": float('inf')
                }
            
            position = int(result['Position']) if pd.notna(result['Position']) else 999
            team_results[team]["drivers"].append({
                "name": result['FullName'],
                "position": position
            })
            team_results[team]["best_position"] = min(team_results[team]["best_position"], position)
        
        # Convert to list and sort by best position
        constructors = []
        for idx, (team_name, data) in enumerate(sorted(team_results.items(), key=lambda x: x[1]["best_position"])):
            constructor_data = {
                "id": idx + 1,
                "name": team_name,
                "position": idx + 1,
                "points": 0,  # Would need championship data
                "drivers": data["drivers"],
                "color": "#000000",  # Default color, could be enhanced
                "logo": ""  # Would need team logo mapping
            }
            constructors.append(constructor_data)
        
        result_data = {"constructors": constructors, "total": len(constructors)}
        
        # Cache for 15 minutes
        if redis_client:
            redis_client.setex(cache_key, 900, json.dumps(result_data))
        
        return jsonify(result_data)
        
    except Exception as e:
        return jsonify({"error": str(e), "message": f"Failed to fetch constructors for race {race_id}"}), 500

@app.route('/race/<race_id>/laptimes')
def get_laptimes(race_id):
    """Get lap time data for a race"""
    try:
        # Check cache first
        cache_key = f"laptimes_{race_id}"
        if redis_client:
            cached = redis_client.get(cache_key)
            if cached:
                return jsonify(json.loads(cached))
        
        session_type = request.args.get('session', 'R')
        drivers = request.args.get('drivers', '').split(',') if request.args.get('drivers') else []
        
        session = fastf1.get_session(2024, int(race_id), session_type)
        session.load()
        
        if session.laps is None:
            return jsonify({"error": "No lap data available for this session"}), 404
        
        # Filter by drivers if specified
        laps_data = session.laps
        if drivers:
            laps_data = laps_data[laps_data['Driver'].isin(drivers)]
        
        laptimes = []
        for idx, lap in laps_data.iterrows():
            if pd.notna(lap['LapTime']):
                laptime_data = {
                    "driver": lap['Driver'],
                    "lap_number": int(lap['LapNumber']),
                    "time": lap['LapTime'].total_seconds(),
                    "sector1": lap['Sector1Time'].total_seconds() if pd.notna(lap['Sector1Time']) else None,
                    "sector2": lap['Sector2Time'].total_seconds() if pd.notna(lap['Sector2Time']) else None,
                    "sector3": lap['Sector3Time'].total_seconds() if pd.notna(lap['Sector3Time']) else None,
                    "position": int(lap['Position']) if pd.notna(lap['Position']) else None,
                    "compound": lap['Compound'] if 'Compound' in lap else None
                }
                laptimes.append(laptime_data)
        
        result_data = {"laptimes": laptimes, "total": len(laptimes)}
        
        # Cache for 10 minutes
        if redis_client:
            redis_client.setex(cache_key, 600, json.dumps(result_data))
        
        return jsonify(result_data)
        
    except Exception as e:
        return jsonify({"error": str(e), "message": f"Failed to fetch lap times for race {race_id}"}), 500

@app.route('/race/<race_id>/telemetry')
def get_telemetry(race_id):
    """Get telemetry data for a race"""
    try:
        # Check cache first
        cache_key = f"telemetry_{race_id}"
        if redis_client:
            cached = redis_client.get(cache_key)
            if cached:
                return jsonify(json.loads(cached))
        
        session_type = request.args.get('session', 'R')
        driver = request.args.get('driver', 'VER')  # Default to Verstappen
        lap_number = int(request.args.get('lap', 1))
        
        session = fastf1.get_session(2024, int(race_id), session_type)
        session.load()
        
        # Get specific lap for driver
        driver_laps = session.laps.pick_driver(driver)
        if driver_laps.empty:
            return jsonify({"error": f"No data found for driver {driver}"}), 404
        
        lap = driver_laps.pick_lap(lap_number)
        if lap is None:
            return jsonify({"error": f"No data found for lap {lap_number}"}), 404
        
        # Get telemetry data
        telemetry = lap.get_telemetry()
        
        telemetry_data = []
        for idx, point in telemetry.iterrows():
            data_point = {
                "distance": float(point['Distance']),
                "speed": float(point['Speed']),
                "throttle": float(point['Throttle']),
                "brake": float(point['Brake']),
                "gear": int(point['nGear']) if pd.notna(point['nGear']) else 0,
                "rpm": int(point['RPM']) if pd.notna(point['RPM']) else 0
            }
            telemetry_data.append(data_point)
        
        result_data = {
            "driver": driver,
            "lap_number": lap_number,
            "telemetry": telemetry_data,
            "total_points": len(telemetry_data)
        }
        
        # Cache for 5 minutes
        if redis_client:
            redis_client.setex(cache_key, 300, json.dumps(result_data))
        
        return jsonify(result_data)
        
    except Exception as e:
        return jsonify({"error": str(e), "message": f"Failed to fetch telemetry for race {race_id}"}), 500

@app.route('/historical')
def get_historical_data():
    """Get historical data for multiple seasons"""
    try:
        start_year = int(request.args.get('start_year', 2020))
        end_year = int(request.args.get('end_year', 2024))
        
        if start_year > end_year:
            return jsonify({"error": "Invalid year range", "message": "start_year must be <= end_year"}), 400
        
        if end_year - start_year > 5:
            return jsonify({"error": "Year range too large", "message": "Maximum 5 years allowed"}), 400
        
        logger.info(f"Fetching historical data from {start_year} to {end_year}")
        
        # Use the data extractor
        historical_data = extractor.get_historical_data(start_year, end_year)
        
        # Convert to API format
        result = {}
        for year, season_data in historical_data.items():
            result[year] = {
                "year": season_data.year,
                "races": [to_dict(race) for race in season_data.races],
                "drivers": [to_dict(driver) for driver in season_data.drivers],
                "constructors": [to_dict(constructor) for constructor in season_data.constructors]
            }
        
        return jsonify({"historical_data": result, "years": list(historical_data.keys())})
        
    except Exception as e:
        logger.error(f"Failed to fetch historical data: {e}")
        return jsonify({"error": str(e), "message": "Failed to fetch historical data"}), 500

@app.route('/extract/race/<race_id>')
def extract_race_data(race_id):
    """Extract and return complete race data for database integration"""
    try:
        year = int(request.args.get('year', 2024))
        session_type = request.args.get('session', 'R')
        logger.info(f"Extracting complete race data for {year} race {race_id}")
        
        # Get all race data
        race_data = extractor.get_race_data(year, int(race_id), session_type)
        drivers = extractor.get_drivers_data(year, int(race_id), session_type)
        constructors = extractor.get_constructors_data(year, int(race_id), session_type)
        lap_times = extractor.get_lap_times_data(year, int(race_id), session_type)
        
        # Get telemetry for first few drivers (sample)
        telemetry_data = []
        for driver in drivers[:3]:  # Limit to first 3 drivers
            driver_telemetry = extractor.get_telemetry_data(year, int(race_id), session_type, driver.abbreviation, 1)
            telemetry_data.extend(driver_telemetry)
        
        result = {
            "race": to_dict(race_data) if race_data else None,
            "drivers": [to_dict(driver) for driver in drivers],
            "constructors": [to_dict(constructor) for constructor in constructors],
            "lap_times": [to_dict(lap) for lap in lap_times],
            "telemetry": [to_dict(point) for point in telemetry_data],
            "summary": {
                "race_id": race_id,
                "year": year,
                "session_type": session_type,
                "drivers_count": len(drivers),
                "constructors_count": len(constructors),
                "lap_times_count": len(lap_times),
                "telemetry_points_count": len(telemetry_data)
            }
        }
        
        return jsonify(result)
        
    except Exception as e:
        logger.error(f"Failed to extract race data for race {race_id}: {e}")
        return jsonify({"error": str(e), "message": f"Failed to extract race data for race {race_id}"}), 500

@app.route('/pipeline/process-race/<race_id>')
def process_race_pipeline(race_id):
    """Process complete race data through the pipeline"""
    try:
        year = int(request.args.get('year', 2024))
        session_type = request.args.get('session', 'R')
        include_telemetry = request.args.get('include_telemetry', 'true').lower() == 'true'
        max_telemetry_drivers = int(request.args.get('max_telemetry_drivers', '3'))
        
        logger.info(f"Processing race {race_id} through pipeline")
        
        result = pipeline.process_race(
            year, int(race_id), session_type, 
            include_telemetry, max_telemetry_drivers
        )
        
        return jsonify(result)
        
    except Exception as e:
        logger.error(f"Failed to process race {race_id} through pipeline: {e}")
        return jsonify({"error": str(e), "message": f"Failed to process race {race_id}"}), 500

@app.route('/pipeline/process-season')
def process_season_pipeline():
    """Process complete season through the pipeline"""
    try:
        year = int(request.args.get('year', 2024))
        include_telemetry = request.args.get('include_telemetry', 'false').lower() == 'true'
        
        logger.info(f"Processing season {year} through pipeline")
        
        result = pipeline.process_season(year, include_telemetry)
        
        return jsonify(result)
        
    except Exception as e:
        logger.error(f"Failed to process season {year} through pipeline: {e}")
        return jsonify({"error": str(e), "message": f"Failed to process season {year}"}), 500

@app.route('/pipeline/process-historical')
def process_historical_pipeline():
    """Process historical data through the pipeline"""
    try:
        start_year = int(request.args.get('start_year', 2020))
        end_year = int(request.args.get('end_year', 2024))
        include_telemetry = request.args.get('include_telemetry', 'false').lower() == 'true'
        
        if start_year > end_year:
            return jsonify({"error": "Invalid year range", "message": "start_year must be <= end_year"}), 400
        
        if end_year - start_year > 5:
            return jsonify({"error": "Year range too large", "message": "Maximum 5 years allowed"}), 400
        
        logger.info(f"Processing historical data from {start_year} to {end_year} through pipeline")
        
        result = pipeline.process_historical_data(start_year, end_year, include_telemetry)
        
        return jsonify(result)
        
    except Exception as e:
        logger.error(f"Failed to process historical data through pipeline: {e}")
        return jsonify({"error": str(e), "message": "Failed to process historical data"}), 500

@app.route('/pipeline/stats')
def get_pipeline_stats():
    """Get pipeline processing statistics"""
    try:
        stats = pipeline.get_processing_stats()
        return jsonify(stats)
        
    except Exception as e:
        logger.error(f"Failed to get pipeline stats: {e}")
        return jsonify({"error": str(e), "message": "Failed to get pipeline stats"}), 500

@app.route('/pipeline/validate/<race_id>')
def validate_race_data(race_id):
    """Validate data consistency for a race"""
    try:
        result = pipeline.validate_data_consistency(int(race_id))
        return jsonify(result)
        
    except Exception as e:
        logger.error(f"Failed to validate race {race_id}: {e}")
        return jsonify({"error": str(e), "message": f"Failed to validate race {race_id}"}), 500

@app.route('/pipeline/cleanup')
def cleanup_old_data():
    """Clean up old data"""
    try:
        days_old = int(request.args.get('days_old', '30'))
        result = pipeline.cleanup_old_data(days_old)
        return jsonify({"deleted_records": result, "days_old": days_old})
        
    except Exception as e:
        logger.error(f"Failed to cleanup old data: {e}")
        return jsonify({"error": str(e), "message": "Failed to cleanup old data"}), 500

@app.route('/pipeline/reset-stats')
def reset_pipeline_stats():
    """Reset pipeline statistics"""
    try:
        pipeline.reset_stats()
        return jsonify({"message": "Pipeline statistics reset successfully"})
        
    except Exception as e:
        logger.error(f"Failed to reset pipeline stats: {e}")
        return jsonify({"error": str(e), "message": "Failed to reset pipeline stats"}), 500

if __name__ == '__main__':
    port = int(os.getenv('PORT', 5000))
    debug = os.getenv('FLASK_ENV') == 'development'
    app.run(host='0.0.0.0', port=port, debug=debug)
